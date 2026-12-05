<script setup lang="ts">
  // Create or edit a recurring maintenance schedule. Pass `schedule` to edit; pass `entityId`
  // to create one for a fixed item (the item tab); with neither, the user picks the item.
  import FormCheckbox from "~/components/Form/Checkbox.vue";
  import { useI18n } from "vue-i18n";
  import { DialogRoot } from "reka-ui";
  import { Button } from "@/components/ui/button";
  import { DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
  import { Input } from "@/components/ui/input";
  import { Label } from "@/components/ui/label";
  import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
  import { Textarea } from "@/components/ui/textarea";
  import type { XRecurring, XRecurringInput } from "../lib/api/client";
  import {
    MAX_INTERVAL,
    RECURRING_ANCHORS,
    RECURRING_UNITS,
    emptyRecurringForm,
    formToInput,
    recurringToForm,
  } from "../lib/recurring";
  import type { RecurringForm } from "../lib/recurring";
  import { useItemNames } from "../composables/useItemNames";
  import ItemPicker from "./ItemPicker.vue";

  const props = defineProps<{ schedule?: XRecurring | null; entityId?: string | null; saving?: boolean }>();
  const open = defineModel<boolean>("open", { required: true });
  const emit = defineEmits<{ (e: "submit", input: XRecurringInput): void }>();

  const { t } = useI18n();
  const { resolve, seed, nameOf } = useItemNames();

  const form = reactive<RecurringForm>(emptyRecurringForm());
  // The item can be changed only when creating from the overview page.
  const itemFixed = computed(() => !!props.schedule || !!props.entityId);

  watch(
    open,
    async isOpen => {
      if (!isOpen) return;
      const s = props.schedule;
      Object.assign(form, s ? recurringToForm(s) : emptyRecurringForm(props.entityId ?? null));
      if (s?.entity_name) seed([{ id: s.entity_id, name: s.entity_name }]);
      await resolve([form.entity_id]);
    },
    { immediate: true }
  );

  const input = computed(() => formToInput(form));

  async function pickItem(item: { id: string; name: string }) {
    form.entity_id = item.id;
    seed([item]);
    await resolve([item.id]);
  }

  function submit() {
    if (input.value) emit("submit", input.value);
  }
</script>

<template>
  <DialogRoot v-model:open="open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>{{ schedule ? t("x.recurring.edit") : t("x.recurring.new") }}</DialogTitle>
      </DialogHeader>

      <form class="flex flex-col gap-3" @submit.prevent="submit">
        <div class="flex flex-col gap-1.5">
          <Label for="x-r-item">{{ t("x.recurring.form.item") }}</Label>
          <div
            v-if="form.entity_id"
            class="flex items-center justify-between gap-2 rounded-md border px-3 py-1.5 text-sm"
            data-testid="x-r-item-chosen"
          >
            <span class="truncate">{{ nameOf(form.entity_id) ?? t("x.recurring.item_gone") }}</span>
            <Button v-if="!itemFixed" type="button" size="sm" variant="ghost" @click="form.entity_id = null">
              {{ t("x.recurring.form.change_item") }}
            </Button>
          </div>
          <ItemPicker v-else input-id="x-r-item" @pick="pickItem" />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label for="x-r-name">{{ t("x.recurring.form.name") }}</Label>
          <Input
            id="x-r-name"
            v-model="form.name"
            maxlength="255"
            :placeholder="t('x.recurring.form.name_placeholder')"
            required
          />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label for="x-r-desc">{{ t("x.recurring.form.description") }}</Label>
          <Textarea id="x-r-desc" v-model="form.description" rows="2" maxlength="2000" />
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div class="flex flex-col gap-1.5">
            <Label for="x-r-n">{{ t("x.recurring.form.every") }}</Label>
            <div class="flex gap-2">
              <Input
                id="x-r-n"
                v-model="form.interval_n"
                type="number"
                min="1"
                :max="MAX_INTERVAL"
                step="1"
                inputmode="numeric"
                class="w-20"
                data-testid="x-r-interval"
              />
              <Select v-model="form.interval_unit">
                <SelectTrigger :aria-label="t('x.recurring.form.unit')" data-testid="x-r-unit">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="u in RECURRING_UNITS" :key="u" :value="u">
                    {{ t(`x.recurring.${Number(form.interval_n) === 1 ? "units" : "units_plural"}.${u}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
          <div class="flex flex-col gap-1.5">
            <Label for="x-r-next">{{
              schedule ? t("x.recurring.form.next_date") : t("x.recurring.form.first_date")
            }}</Label>
            <Input id="x-r-next" v-model="form.next_date" type="date" required />
          </div>
          <div class="flex flex-col gap-1.5">
            <Label for="x-r-anchor">{{ t("x.recurring.form.anchor") }}</Label>
            <Select v-model="form.anchor">
              <SelectTrigger id="x-r-anchor"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="a in RECURRING_ANCHORS" :key="a" :value="a">
                  {{ t(`x.recurring.anchors.${a}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex flex-col gap-1.5">
            <Label for="x-r-cost">{{ t("x.recurring.form.est_cost") }}</Label>
            <Input id="x-r-cost" v-model="form.est_cost" type="number" min="0" step="0.01" inputmode="decimal" />
          </div>
        </div>
        <p class="text-xs text-muted-foreground">{{ t(`x.recurring.anchor_hint.${form.anchor}`) }}</p>
        <FormCheckbox v-if="schedule" v-model="form.active" :label="t('x.recurring.form.active')" />

        <DialogFooter>
          <Button type="button" variant="ghost" @click="open = false">{{ t("x.projects.form.cancel") }}</Button>
          <Button type="submit" :disabled="!input || saving" data-testid="x-r-save">
            {{ schedule ? t("x.recurring.form.save") : t("x.recurring.form.create") }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </DialogRoot>
</template>

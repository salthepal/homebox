<script setup lang="ts">
  // Recurring maintenance schedules with their actions (new, edit, skip, pause, delete). With
  // `entityId` it shows and creates one item's schedules (the item tab); without, all of them.
  import { useI18n } from "vue-i18n";
  import { Badge } from "@/components/ui/badge";
  import { Button } from "@/components/ui/button";
  import MdiPlus from "~icons/mdi/plus";
  import type { XRecurring, XRecurringInput } from "../lib/api/client";
  import { useCustomApi } from "../lib/api/client";
  import { dueState, everyLabel, withActive } from "../lib/recurring";
  import { useAction } from "../composables/useAction";
  import { fmtDay } from "../composables/useDates";
  import { useMoney } from "../composables/useMoney";
  import RecurringFormDialog from "./RecurringFormDialog.vue";

  const props = defineProps<{ entityId?: string | null }>();

  const { t } = useI18n();
  const api = useCustomApi();
  const confirm = useConfirm();
  const formatMoney = useMoney();

  const loadFailed = ref(false);
  const { data: schedules, refresh } = await useAsyncData(
    () => `x-recurring-${props.entityId ?? "all"}`,
    async () => {
      try {
        const resp = await api.listRecurring(props.entityId ?? undefined);
        loadFailed.value = resp.error;
        return resp.error ? ([] as XRecurring[]) : (resp.data ?? []);
      } catch {
        loadFailed.value = true;
        return [] as XRecurring[];
      }
    },
    { watch: [() => props.entityId] }
  );

  const showForm = ref(false);
  const editing = ref<XRecurring | null>(null);
  const { busy, run } = useAction();

  function openNew() {
    editing.value = null;
    showForm.value = true;
  }

  function openEdit(s: XRecurring) {
    editing.value = s;
    showForm.value = true;
  }

  async function save(input: XRecurringInput) {
    const s = editing.value;
    const resp = await run(() => (s ? api.updateRecurring(s.id, input) : api.createRecurring(input)), {
      success: s ? t("x.recurring.toast.saved") : t("x.recurring.toast.created"),
    });
    if (!resp) return;
    showForm.value = false;
    await refresh();
  }

  async function skip(s: XRecurring) {
    if (!(await confirm.open(t("x.recurring.skip_prompt", { name: s.name, date: fmtDay(s.next_date) }))).data) return;
    if (await run(() => api.skipRecurring(s.id), { success: t("x.recurring.toast.skipped") })) await refresh();
  }

  async function setActive(s: XRecurring, active: boolean) {
    const resp = await run(() => api.updateRecurring(s.id, withActive(s, active)), {
      success: active ? t("x.recurring.toast.resumed") : t("x.recurring.toast.paused"),
    });
    if (resp) await refresh();
  }

  async function remove(s: XRecurring) {
    if (!(await confirm.open(t("x.recurring.delete_prompt", { name: s.name }))).data) return;
    if (await run(() => api.deleteRecurring(s.id), { success: t("x.recurring.toast.deleted") })) await refresh();
  }

  const every = (s: XRecurring) => everyLabel(t, s.interval_n, s.interval_unit);

  const badge = {
    overdue: "destructive",
    soon: "default",
    later: "outline",
    paused: "secondary",
  } as const;
</script>

<template>
  <div class="flex flex-col gap-3">
    <div class="flex justify-end">
      <Button data-testid="x-recurring-new" @click="openNew">
        <MdiPlus />
        {{ t("x.recurring.new") }}
      </Button>
    </div>

    <div v-if="loadFailed" class="flex flex-col items-start gap-2 text-sm text-destructive">
      <p>{{ t("x.recurring.load_error") }}</p>
      <Button variant="outline" size="sm" @click="refresh()">{{ t("x.projects.retry") }}</Button>
    </div>
    <p v-else-if="!(schedules ?? []).length" class="text-muted-foreground" data-testid="x-recurring-empty">
      {{ entityId ? t("x.recurring.empty_item") : t("x.recurring.empty") }}
    </p>
    <ul v-else class="grid grid-cols-1 gap-3 lg:grid-cols-2" data-testid="x-recurring-list">
      <li
        v-for="s in schedules"
        :key="s.id"
        class="flex flex-col gap-2 rounded-lg border bg-card p-3 text-card-foreground shadow-sm"
        :class="s.active ? '' : 'opacity-70'"
        data-testid="x-recurring-row"
      >
        <div class="flex items-start justify-between gap-2">
          <div class="flex min-w-0 flex-col">
            <span class="font-medium leading-tight">{{ s.name }}</span>
            <NuxtLink
              v-if="!entityId"
              :to="`/item/${s.entity_id}/recurring`"
              class="truncate text-sm text-muted-foreground hover:underline"
            >
              {{ s.entity_name || t("x.recurring.item_gone") }}
            </NuxtLink>
          </div>
          <Badge :variant="badge[dueState(s)]" class="shrink-0" data-testid="x-recurring-state">
            {{ t(`x.recurring.state.${dueState(s)}`) }}
          </Badge>
        </div>
        <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 text-sm">
          <dt class="text-muted-foreground">{{ t("x.recurring.next") }}</dt>
          <dd>{{ fmtDay(s.next_date) }}</dd>
          <dt class="text-muted-foreground">{{ t("x.recurring.repeats") }}</dt>
          <dd>
            {{ every(s) }}<span v-if="s.anchor === 'fixed'"> · {{ t("x.recurring.anchors.fixed") }}</span>
          </dd>
          <template v-if="s.last_completed_date">
            <dt class="text-muted-foreground">{{ t("x.recurring.last_done") }}</dt>
            <dd>{{ fmtDay(s.last_completed_date) }}</dd>
          </template>
          <template v-if="s.est_cost != null">
            <dt class="text-muted-foreground">{{ t("x.recurring.form.est_cost") }}</dt>
            <dd>{{ formatMoney(s.est_cost) }}</dd>
          </template>
        </dl>
        <div class="flex flex-wrap gap-1">
          <Button size="sm" variant="outline" :disabled="busy" @click="openEdit(s)">{{
            t("x.recurring.actions.edit")
          }}</Button>
          <Button
            v-if="s.active"
            size="sm"
            variant="outline"
            :disabled="busy"
            data-testid="x-recurring-skip"
            @click="skip(s)"
          >
            {{ t("x.recurring.actions.skip") }}
          </Button>
          <Button size="sm" variant="outline" :disabled="busy" @click="setActive(s, !s.active)">
            {{ s.active ? t("x.recurring.actions.pause") : t("x.recurring.actions.resume") }}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            class="text-destructive"
            :disabled="busy"
            data-testid="x-recurring-delete"
            @click="remove(s)"
          >
            {{ t("x.recurring.actions.delete") }}
          </Button>
        </div>
      </li>
    </ul>

    <RecurringFormDialog
      v-model:open="showForm"
      :schedule="editing"
      :entity-id="entityId"
      :saving="busy"
      @submit="save"
    />
  </div>
</template>

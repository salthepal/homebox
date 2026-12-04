<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import { Button } from "@/components/ui/button";
  import { Input } from "@/components/ui/input";
  import { Label } from "@/components/ui/label";
  import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
  import MdiCheck from "~icons/mdi/check";
  import MdiMagnify from "~icons/mdi/magnify";
  import MdiPlus from "~icons/mdi/plus";
  import type { XProject, XProjectInput, XProjectSort, XProjectStatus } from "../../../lib/api/client";
  import { useCustomApi } from "../../../lib/api/client";
  import {
    PROJECT_SORTS,
    PROJECT_STATUSES,
    boardQueryToRoute,
    groupByStatus,
    parseBoardQuery,
  } from "../../../lib/projects";
  import type { BoardQuery } from "../../../lib/projects";
  import ProjectCard from "../../../components/ProjectCard.vue";
  import ProjectFormDialog from "../../../components/ProjectFormDialog.vue";
  import { useAction } from "../../../composables/useAction";

  const { t } = useI18n();
  const api = useCustomApi();
  const route = useRoute();
  const router = useRouter();

  definePageMeta({
    middleware: ["auth"],
  });
  useHead({
    title: "HomeBox | " + t("x.projects.title"),
  });

  // The filters live in the URL (?q=&status=a,b&sort=), so they survive reloads and can be shared.
  const board = computed(() => parseBoardQuery(route.query));
  const filtered = computed(() => !!board.value.q.trim() || board.value.statuses.length > 0);

  function setBoard(patch: Partial<BoardQuery>) {
    router.replace({ query: boardQueryToRoute({ ...board.value, ...patch }) });
  }

  // The search box updates the URL after a short pause.
  const search = ref(board.value.q);
  let timer: ReturnType<typeof setTimeout> | undefined;
  watch(search, q => {
    clearTimeout(timer);
    timer = setTimeout(() => setBoard({ q }), 300);
  });
  watch(
    () => board.value.q,
    q => {
      if (q !== search.value.trim()) search.value = q;
    }
  );
  onBeforeUnmount(() => clearTimeout(timer));

  function toggleStatus(s: XProjectStatus) {
    const cur = board.value.statuses;
    setBoard({ statuses: cur.includes(s) ? cur.filter(x => x !== s) : [...cur, s] });
  }

  function clearFilters() {
    search.value = "";
    setBoard({ q: "", statuses: [] });
  }

  const loadFailed = ref(false);
  const { data: projects, refresh } = await useAsyncData(
    "x-projects",
    async () => {
      try {
        // The board only shows progress and totals, which the server computes over every step.
        const resp = await api.listProjects({
          q: board.value.q,
          status: board.value.statuses,
          sort: board.value.sort,
          include_steps: false,
        });
        loadFailed.value = resp.error;
        return resp.error ? ([] as XProject[]) : (resp.data ?? []);
      } catch {
        loadFailed.value = true;
        return [] as XProject[];
      }
    },
    { watch: [board] }
  );

  const grouped = computed(() => groupByStatus(projects.value ?? []));
  // With a status filter, exactly those columns show. Otherwise terminal statuses are hidden
  // while empty, so the board stays compact.
  const visibleStatuses = computed(() =>
    board.value.statuses.length
      ? PROJECT_STATUSES.filter(s => board.value.statuses.includes(s))
      : PROJECT_STATUSES.filter(s => grouped.value[s].length > 0 || !["done", "cancelled"].includes(s))
  );

  const showNew = ref(false);
  const { busy: saving, run } = useAction();

  async function create(input: XProjectInput) {
    const resp = await run(() => api.createProject(input), {
      success: t("x.projects.toast.created"),
      failed: t("x.projects.toast.failed"),
    });
    if (!resp) return;
    showNew.value = false;
    await refresh();
    await router.push(`/x/projects/${resp.data.id}`);
  }
</script>

<template>
  <div>
    <BaseContainer class="flex flex-col gap-4">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <BaseSectionHeader> {{ t("x.projects.title") }} </BaseSectionHeader>
          <p class="text-sm text-muted-foreground">{{ t("x.projects.subtitle") }}</p>
        </div>
        <Button data-testid="x-new-project" @click="showNew = true">
          <MdiPlus />
          {{ t("x.projects.new") }}
        </Button>
      </div>

      <div class="flex flex-col gap-3 sm:flex-row sm:items-end" data-testid="x-projects-filters">
        <div class="relative flex-1">
          <MdiMagnify class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="search"
            type="search"
            class="pl-8"
            :placeholder="t('x.projects.board.search')"
            :aria-label="t('x.projects.board.search')"
            data-testid="x-projects-search"
          />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label for="x-projects-sort" class="text-xs text-muted-foreground">{{ t("x.projects.board.sort") }}</Label>
          <Select :model-value="board.sort" @update:model-value="v => setBoard({ sort: v as XProjectSort })">
            <SelectTrigger id="x-projects-sort" class="w-full sm:w-48" data-testid="x-projects-sort">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="s in PROJECT_SORTS" :key="s" :value="s">
                {{ t(`x.projects.board.sort_by.${s}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2" role="group" :aria-label="t('x.projects.board.status_filter')">
        <Button
          v-for="s in PROJECT_STATUSES"
          :key="s"
          size="sm"
          :variant="board.statuses.includes(s) ? 'default' : 'outline'"
          class="h-7 rounded-full px-3 text-xs"
          :aria-pressed="board.statuses.includes(s)"
          :data-testid="`x-status-chip-${s}`"
          @click="toggleStatus(s)"
        >
          <MdiCheck v-if="board.statuses.includes(s)" class="size-3" />
          {{ t(`x.projects.status.${s}`) }}
        </Button>
        <Button v-if="filtered" size="sm" variant="ghost" class="h-7 text-xs" @click="clearFilters">
          {{ t("x.projects.board.clear") }}
        </Button>
      </div>

      <div v-if="loadFailed" class="flex flex-col items-start gap-2 text-sm text-destructive">
        <p>{{ t("x.projects.load_error") }}</p>
        <Button variant="outline" size="sm" data-testid="x-projects-retry" @click="refresh()">{{
          t("x.projects.retry")
        }}</Button>
      </div>
      <p
        v-else-if="!(projects ?? []).length && filtered"
        class="text-muted-foreground"
        data-testid="x-projects-no-match"
      >
        {{ t("x.projects.board.no_matches") }}
      </p>
      <p v-else-if="!(projects ?? []).length" class="text-muted-foreground" data-testid="x-projects-empty">
        {{ t("x.projects.empty") }}
      </p>

      <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3" data-testid="x-projects-board">
        <section
          v-for="status in visibleStatuses"
          :key="status"
          class="flex flex-col gap-2 rounded-lg bg-muted/40 p-3"
          :data-testid="`x-column-${status}`"
        >
          <h2 class="flex items-center justify-between text-sm font-semibold">
            {{ t(`x.projects.status.${status}`) }}
            <span class="text-xs font-normal text-muted-foreground">{{ grouped[status].length }}</span>
          </h2>
          <ProjectCard v-for="p in grouped[status]" :key="p.id" :project="p" />
          <p v-if="!grouped[status].length" class="text-xs text-muted-foreground">
            {{ t("x.projects.none_in_status") }}
          </p>
        </section>
      </div>
    </BaseContainer>

    <ProjectFormDialog v-model:open="showNew" :saving="saving" @submit="create" />
  </div>
</template>

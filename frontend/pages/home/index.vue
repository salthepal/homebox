<script setup lang="ts">
  // Home page (TASKS H5, H6, S3): the house dashboard, in place of upstream's inventory overview, so
  // there is one Home instead of a Home and a House. The house's profile and style switch, upstream's quick
  // statistics and recently added items, active project countdowns, the maintenance season, floors
  // (in place of upstream's storage locations) and tags. Frontend only: upstream's items/tree/stats
  // API plus the custom projects and recurring endpoints.
  import { useI18n } from "vue-i18n";
  import { statCardData } from "./statistics";
  import { itemsTable } from "./table";
  import { useTagStore } from "~/stores/tags";
  import BaseCard from "@/components/Base/Card.vue";
  import StatCard from "~/components/global/StatCard/StatCard.vue";
  import ItemCard from "~/components/Item/Card.vue";
  import TagChip from "~/components/Tag/Chip.vue";
  import ItemTable from "~/components/Item/View/Table.vue";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import { Button } from "@/components/ui/button";
  import { Progress } from "@/components/ui/progress";
  import MdiPencil from "~icons/mdi/pencil";
  import MdiClose from "~icons/mdi/close";
  import type { EntityOut } from "~~/lib/api/types/data-contracts";
  import { useCustomApi } from "~~/layers/custom/lib/api/client";
  import { countdowns, factsFromFields, floorsFromTree, upcomingByMonth } from "~~/layers/custom/lib/house";
  import type { TreeNode } from "~~/layers/custom/lib/house";
  import { localDay } from "~~/layers/custom/lib/projects";
  import { fmtDay } from "~~/layers/custom/composables/useDates";
  import GibsonFacade from "~~/layers/custom/components/GibsonFacade.vue";
  import HouseStyleSwitch from "~~/layers/custom/components/HouseStyleSwitch.vue";
  import ItemPicker from "~~/layers/custom/components/ItemPicker.vue";

  const { t, locale } = useI18n();
  const api = useUserApi();
  const xapi = useCustomApi();

  definePageMeta({
    middleware: ["auth"],
  });
  useHead({
    title: "HomeBox | " + t("menu.home"),
  });

  const breakpoints = useBreakpoints();
  const stats = statCardData(api);
  const recent = itemsTable(api);
  const tagStore = useTagStore();
  const tags = computed(() => tagStore.tags);

  const today = localDay();

  // ---- The house item: chosen once, defaulting to the first item named "Whole House" ----
  const houseId = useLocalStorage<string | null>("homebox/x/house/entity-id", null);
  const picking = ref(false);

  async function findDefaultHouse(): Promise<string | null> {
    const { data } = await api.items.getAll({ q: "Whole House", pageSize: 10 });
    const items = data?.items ?? [];
    return (items.find(i => i.name.trim().toLowerCase() === "whole house") ?? items[0])?.id ?? null;
  }

  const { data: house, refresh: refreshHouse } = await useAsyncData<EntityOut | null>("x-house-item", async () => {
    let id = houseId.value;
    if (!id) {
      id = await findDefaultHouse();
      if (!id) return null;
    }
    const { data, error } = await api.items.get(id);
    if (error || !data) {
      if (houseId.value) houseId.value = null;
      return null;
    }
    return data;
  });

  function pickHouse(item: { id: string }) {
    houseId.value = item.id;
    picking.value = false;
    refreshHouse();
  }

  const facts = computed(() => factsFromFields(house.value?.fields, t("global.yes"), t("global.no")));

  // ---- Projects, schedules, floors (each fails on its own) ----
  const { data: projects } = await useAsyncData("x-house-projects", async () => {
    const { data, error } = await xapi.listProjects({ include_steps: false, sort: "target_date" });
    return error ? null : data;
  });
  const { data: schedules } = await useAsyncData("x-house-recurring", async () => {
    const { data, error } = await xapi.listRecurring();
    return error ? null : data;
  });
  const { data: tree } = await useAsyncData("x-house-tree", async () => {
    const { data, error } = await api.items.getTree({ withItems: true });
    return error ? null : (data as unknown as TreeNode[]);
  });

  const upcoming = computed(() => countdowns(projects.value ?? [], today));
  const season = computed(() => upcomingByMonth(schedules.value ?? [], today));
  const floors = computed(() => floorsFromTree(tree.value));

  function monthLabel(key: string): string {
    if (key === "overdue") return t("x.house.season.overdue");
    const [y, m] = key.split("-").map(Number);
    return new Intl.DateTimeFormat(locale.value, { month: "long", year: "numeric" }).format(new Date(y!, m! - 1, 1));
  }

  function daysLabel(days: number): string {
    if (days === 0) return t("x.house.countdown.today");
    if (days < 0) return t("x.house.countdown.overdue", { n: -days });
    return t("x.house.countdown.days", { n: days });
  }
</script>

<template>
  <BaseContainer class="flex flex-col gap-6">
    <!-- Profile -->
    <section
      class="grid overflow-hidden rounded-lg border bg-card text-card-foreground shadow-sm sm:grid-cols-[minmax(0,13rem)_1fr]"
    >
      <div class="mx-auto w-40 border-b-4 border-primary sm:w-auto sm:border-b-0 sm:border-r-4">
        <GibsonFacade :label="t('x.house.facade')" />
      </div>
      <div class="flex flex-col gap-3 p-4 md:py-5 md:pr-5">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="min-w-56 grow">
            <p class="text-xs font-medium uppercase tracking-widest text-muted-foreground">{{ t("x.house.title") }}</p>
            <h1 class="text-3xl font-bold leading-tight" data-testid="x-house-name">
              <NuxtLink v-if="house" :to="`/item/${house.id}`" class="hover:underline">{{ house.name }}</NuxtLink>
              <span v-else>{{ t("x.house.unset") }}</span>
            </h1>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <HouseStyleSwitch />
            <Button
              variant="ghost"
              size="icon"
              :aria-label="picking ? t('global.cancel') : t('x.house.change')"
              :title="picking ? t('global.cancel') : t('x.house.change')"
              @click="picking = !picking"
            >
              <MdiClose v-if="picking" class="size-4" />
              <MdiPencil v-else class="size-4" />
            </Button>
          </div>
        </div>

        <div v-if="picking || !house" class="flex flex-col gap-1">
          <p class="text-sm text-muted-foreground">{{ t("x.house.pick_hint") }}</p>
          <ItemPicker :placeholder="t('x.house.pick')" input-id="x-house-pick" @pick="pickHouse" />
        </div>

        <p v-if="house?.description" class="line-clamp-3 whitespace-pre-line text-sm text-muted-foreground">
          {{ house.description }}
        </p>

        <dl v-if="facts.length" class="grid grid-cols-2 gap-2 md:grid-cols-3 xl:grid-cols-4">
          <div v-for="f in facts" :key="f.label" class="rounded-md border-l-4 border-primary bg-background px-3 py-2">
            <dt class="text-xs uppercase tracking-wide text-muted-foreground">{{ f.label }}</dt>
            <dd class="font-semibold">{{ f.value }}</dd>
          </div>
        </dl>
        <p v-else-if="house" class="text-sm text-muted-foreground">{{ t("x.house.no_facts") }}</p>
      </div>
    </section>

    <!-- Quick statistics (upstream's) -->
    <section class="grid grid-cols-2 gap-2 md:grid-cols-4 md:gap-4" :aria-label="t('home.quick_statistics')">
      <StatCard v-for="(stat, i) in stats" :key="i" :title="stat.label" :value="stat.value" :type="stat.type" />
    </section>

    <!-- Countdowns: active projects only -->
    <section v-if="upcoming.length" class="flex flex-col gap-2">
      <BaseSectionHeader>{{ t("x.house.countdown.title") }}</BaseSectionHeader>
      <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <NuxtLink
          v-for="c in upcoming"
          :key="c.project.id"
          :to="`/x/projects/${c.project.id}`"
          class="flex flex-col gap-2 rounded-lg border border-t-4 border-t-primary bg-card p-3 text-card-foreground shadow-sm transition-colors hover:bg-accent/40"
          data-testid="x-house-countdown"
        >
          <span class="font-medium leading-tight">{{ c.project.name }}</span>
          <span class="text-2xl font-bold" :class="c.days < 0 ? 'text-destructive' : ''">{{ daysLabel(c.days) }}</span>
          <span class="text-xs text-muted-foreground">{{ fmtDay(c.date) }}</span>
          <div v-if="c.project.progress.total" class="flex items-center gap-2 text-xs text-muted-foreground">
            <Progress :model-value="c.percent" class="h-1.5" />
            <span class="shrink-0">{{ c.project.progress.done }}/{{ c.project.progress.total }}</span>
          </div>
        </NuxtLink>
      </div>
    </section>

    <div class="grid gap-6 lg:grid-cols-2">
      <!-- Season -->
      <section class="flex flex-col gap-2">
        <div>
          <BaseSectionHeader>{{ t("x.house.season.title") }}</BaseSectionHeader>
          <p class="text-sm text-muted-foreground">{{ t("x.house.season.subtitle") }}</p>
        </div>
        <p v-if="!season.length" class="rounded-lg border bg-card p-4 text-sm text-muted-foreground">
          {{ t("x.house.season.empty") }}
          <NuxtLink to="/x/recurring" class="underline">{{ t("x.menu.recurring") }}</NuxtLink>
        </p>
        <div v-for="g in season" :key="g.key" class="rounded-lg border bg-card text-card-foreground shadow-sm">
          <h3
            class="border-b px-4 py-2 text-sm font-semibold"
            :class="g.overdue ? 'text-destructive' : 'text-muted-foreground'"
          >
            {{ monthLabel(g.key) }}
          </h3>
          <ul class="divide-y">
            <li v-for="s in g.items" :key="s.id" class="flex items-center justify-between gap-3 px-4 py-2 text-sm">
              <div class="min-w-0">
                <div class="truncate font-medium">{{ s.name }}</div>
                <NuxtLink
                  v-if="s.entity_name"
                  :to="`/item/${s.entity_id}`"
                  class="truncate text-xs text-muted-foreground hover:underline"
                >
                  {{ s.entity_name }}
                </NuxtLink>
              </div>
              <span class="shrink-0 text-xs text-muted-foreground">{{ fmtDay(s.next_date) }}</span>
            </li>
          </ul>
        </div>
      </section>

      <!-- Floors -->
      <section class="flex flex-col gap-2">
        <div>
          <BaseSectionHeader>{{ t("x.house.floors.title") }}</BaseSectionHeader>
          <p class="text-sm text-muted-foreground">{{ t("x.house.floors.subtitle") }}</p>
        </div>
        <p v-if="!floors.length" class="rounded-lg border bg-card p-4 text-sm text-muted-foreground">
          {{ t("x.house.floors.empty") }}
        </p>
        <ol class="flex flex-col gap-1.5">
          <li
            v-for="f in floors"
            :key="f.id"
            class="rounded-md border border-l-4 border-l-secondary bg-card px-4 py-2.5 text-card-foreground shadow-sm"
          >
            <div class="flex items-baseline justify-between gap-2">
              <NuxtLink :to="`/location/${f.id}`" class="font-semibold hover:underline">{{ f.name }}</NuxtLink>
              <span class="shrink-0 text-xs text-muted-foreground">
                {{ t("x.house.floors.items", { n: f.items }) }}
              </span>
            </div>
            <div v-if="f.rooms.length" class="mt-1 flex flex-wrap gap-1">
              <NuxtLink
                v-for="r in f.rooms"
                :key="r.id"
                :to="`/location/${r.id}`"
                class="rounded-sm bg-muted px-1.5 py-0.5 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground"
              >
                {{ r.name }}
              </NuxtLink>
            </div>
          </li>
        </ol>
      </section>
    </div>

    <!-- Recently added (upstream's) -->
    <section class="flex flex-col gap-2">
      <BaseSectionHeader>{{ t("home.recently_added") }}</BaseSectionHeader>
      <p v-if="recent.items.length === 0" class="text-sm text-muted-foreground">{{ t("items.no_results") }}</p>
      <BaseCard v-else-if="breakpoints.lg">
        <ItemTable :items="recent.items" />
      </BaseCard>
      <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <ItemCard v-for="item in recent.items" :key="item.id" :item="item" />
      </div>
    </section>

    <!-- Tags (upstream's) -->
    <section v-if="tags.length" class="flex flex-col gap-2">
      <BaseSectionHeader>{{ t("home.tags") }}</BaseSectionHeader>
      <div class="flex flex-wrap gap-3">
        <TagChip v-for="tag in tags" :key="tag.id" size="lg" :tag="tag" class="shadow-md" />
      </div>
    </section>
  </BaseContainer>
</template>

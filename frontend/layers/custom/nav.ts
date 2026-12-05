// Nav entries injected into frontend/layouts/default.vue through a single spread (a seam).
// The shape mirrors that file's nav array; ids >= 100 avoid clashing with upstream's.
// The fork's pages sit in one "Upkeep" group right after upstream's Maintenance (TASKS H6), using
// the same collapsible shape upstream uses for Profile and Collection. The house page is Home now.
import type { Component, ComputedRef } from "vue";
import type { RouteLocationNormalizedLoaded } from "vue-router";
import MdiHomeClockOutline from "~icons/mdi/home-clock-outline";

type NavChild = { active: ComputedRef<boolean>; id: number; name: ComputedRef<string>; to: string };

export type CustomNavItem = {
  icon: Component;
  active: ComputedRef<boolean>;
  id: number;
  name: ComputedRef<string>;
  to: string;
  collapsible?: NavChild[];
};

export function customNavItems(t: (key: string) => string, route: RouteLocationNormalizedLoaded): CustomNavItem[] {
  const child = (id: number, key: string, to: string): NavChild => ({
    id,
    active: computed(() => route.path.startsWith(to)),
    name: computed(() => t(key)),
    to,
  });

  return [
    {
      icon: MdiHomeClockOutline,
      id: 100,
      active: computed(() => ["/x/projects", "/x/recurring", "/x/calendar"].some(p => route.path.startsWith(p))),
      name: computed(() => t("x.menu.upkeep")),
      to: "/x/projects",
      collapsible: [
        child(101, "x.menu.projects", "/x/projects"),
        child(102, "x.menu.recurring", "/x/recurring"),
        child(103, "x.menu.calendar", "/x/calendar"),
      ],
    },
  ];
}

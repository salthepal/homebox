import { describe, expect, test } from "vitest";
import type { XProject, XRecurring } from "./api/client";
import {
  applyHouseStyle,
  countdowns,
  daysUntil,
  factsFromFields,
  floorsFromTree,
  houseStyleOf,
  upcomingByMonth,
} from "./house";

describe("house style", () => {
  test("houseStyleOf", () => {
    expect(houseStyleOf("gibson")).toBe("light");
    expect(houseStyleOf("gibson-night")).toBe("night");
    expect(houseStyleOf("dracula")).toBe("off");
    expect(houseStyleOf(undefined)).toBe("off");
  });

  test("turning on remembers the current theme", () => {
    expect(applyHouseStyle("light", "dracula", null)).toEqual({ theme: "gibson", saved: "dracula" });
    expect(applyHouseStyle("night", undefined, null)).toEqual({ theme: "gibson-night", saved: "homebox" });
  });

  test("switching between light and night keeps what was remembered", () => {
    expect(applyHouseStyle("night", "gibson", "dracula")).toEqual({ theme: "gibson-night", saved: "dracula" });
    expect(applyHouseStyle("light", "gibson-night", null)).toEqual({ theme: "gibson", saved: "homebox" });
  });

  test("off restores the remembered theme", () => {
    expect(applyHouseStyle("off", "gibson", "dracula")).toEqual({ theme: "dracula", saved: null });
    expect(applyHouseStyle("off", "gibson-night", null)).toEqual({ theme: "homebox", saved: null });
    // a remembered Gibson theme is never restored as "off"
    expect(applyHouseStyle("off", "gibson", "gibson-night")).toEqual({ theme: "homebox", saved: null });
    // already off: nothing changes
    expect(applyHouseStyle("off", "dracula", "winter")).toEqual({ theme: "dracula", saved: null });
  });
});

test("daysUntil", () => {
  expect(daysUntil("2026-12-30", "2026-12-05")).toBe(25);
  expect(daysUntil("2026-12-05", "2026-12-05")).toBe(0);
  expect(daysUntil("2026-12-01", "2026-12-05")).toBe(-4);
  // across a DST change and a year boundary
  expect(daysUntil("2027-03-15", "2027-03-01")).toBe(14);
  expect(daysUntil("2027-01-01", "2026-12-31")).toBe(1);
});

function project(over: Partial<XProject>): XProject {
  return {
    id: "p",
    name: "P",
    description: "",
    status: "in_progress",
    priority: 0,
    target_date: null,
    budget: null,
    started_at: null,
    completed_at: null,
    created_at: "",
    updated_at: "",
    steps: [],
    entity_ids: [],
    entities: [],
    progress: { done: 0, total: 0 },
    est_cost_total: 0,
    actual_cost_total: 0,
    all_steps_complete: false,
    ...over,
  };
}

test("countdowns: active projects with a date, nearest first", () => {
  const list = [
    project({ id: "a", name: "Move-in", target_date: "2027-01-15", progress: { done: 3, total: 12 } }),
    project({ id: "b", name: "Closing", target_date: "2026-12-30T00:00:00Z", progress: { done: 7, total: 13 } }),
    project({ id: "c", name: "Done", status: "done", target_date: "2026-12-10" }),
    project({ id: "d", name: "Cancelled", status: "cancelled", target_date: "2026-12-10" }),
    project({ id: "e", name: "Undated" }),
    project({ id: "f", name: "Late", target_date: "2026-12-01" }),
    project({ id: "g", name: "Paused", status: "on_hold", target_date: "2026-12-08" }),
    project({ id: "h", name: "Someday", status: "idea", target_date: "2026-12-09" }),
    project({ id: "i", name: "Planned", status: "planning", target_date: "2027-02-01" }),
  ];
  const got = countdowns(list, "2026-12-05");
  expect(got.map(c => c.project.id)).toEqual(["f", "b", "a", "i"]);
  expect(got[1]).toMatchObject({ date: "2026-12-30", days: 25, percent: 54 });
  expect(got[0]!.days).toBe(-4);
  expect(got[2]!.percent).toBe(25);
  expect(countdowns(list, "2026-12-05", 1)).toHaveLength(1);
});

function sched(over: Partial<XRecurring>): XRecurring {
  return {
    id: "s",
    entity_id: "e",
    entity_name: "Furnace",
    name: "S",
    description: "",
    est_cost: null,
    interval_n: 1,
    interval_unit: "year",
    anchor: "completion",
    summary: "",
    next_date: "2027-01-10",
    current_entry_id: null,
    last_completed_date: null,
    active: true,
    created_at: "",
    updated_at: "",
    ...over,
  };
}

test("upcomingByMonth: overdue first, then by month, within the window", () => {
  const groups = upcomingByMonth(
    [
      sched({ id: "1", name: "Gutters", next_date: "2027-01-20" }),
      sched({ id: "2", name: "Filter", next_date: "2027-01-05" }),
      sched({ id: "3", name: "Smoke alarms", next_date: "2026-12-01" }),
      sched({ id: "4", name: "Paused", next_date: "2027-01-05", active: false }),
      sched({ id: "5", name: "Far", next_date: "2027-06-01" }),
      sched({ id: "6", name: "Hose bibs", next_date: "2027-02-28" }),
    ],
    "2026-12-05"
  );
  expect(groups.map(g => g.key)).toEqual(["overdue", "2027-01", "2027-02"]);
  expect(groups[0]!.overdue).toBe(true);
  expect(groups[1]!.items.map(s => s.id)).toEqual(["2", "1"]);
  expect(upcomingByMonth([], "2026-12-05")).toEqual([]);
});

test("factsFromFields", () => {
  const base = { textValue: "", numberValue: 0, booleanValue: false };
  expect(
    factsFromFields(
      [
        { ...base, name: "Built", type: "text", textValue: "1897" },
        { ...base, name: "Sq ft", type: "number", numberValue: 2158 },
        { ...base, name: "Sump pump", type: "boolean", booleanValue: false },
        { ...base, name: "Empty", type: "text", textValue: "  " },
        { ...base, name: " ", type: "text", textValue: "no label" },
      ],
      "Yes",
      "No"
    )
  ).toEqual([
    { label: "Built", value: "1897" },
    { label: "Sq ft", value: "2158" },
    { label: "Sump pump", value: "No" },
  ]);
  expect(factsFromFields(null)).toEqual([]);
});

test("floorsFromTree", () => {
  const item = (id: string) => ({ id, name: id, type: "item", children: [] });
  const floors = floorsFromTree([
    {
      id: "b",
      name: "Basement",
      type: "location",
      children: [
        { id: "mech", name: "Mechanical", type: "location", children: [item("furnace"), item("water heater")] },
        item("dehumidifier"),
      ],
    },
    { id: "stray", name: "Stray item", type: "item", children: [] },
    { id: "a", name: "Attic", type: "location", children: [] },
  ]);
  expect(floors).toEqual([
    { id: "b", name: "Basement", rooms: [{ id: "mech", name: "Mechanical" }], items: 3 },
    { id: "a", name: "Attic", rooms: [], items: 0 },
  ]);
  expect(floorsFromTree(undefined)).toEqual([]);
});

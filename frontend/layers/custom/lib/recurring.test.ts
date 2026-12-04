import { describe, expect, test } from "vitest";
import type { XRecurring } from "./api/client";
import {
  dueState,
  emptyRecurringForm,
  everyLabel,
  formToInput,
  parseInterval,
  recurringToForm,
  withActive,
} from "./recurring";

const sched: XRecurring = {
  id: "s1",
  entity_id: "e1",
  entity_name: "Furnace",
  name: "Replace filter",
  description: "16x25x1",
  est_cost: 25,
  interval_n: 3,
  interval_unit: "month",
  anchor: "completion",
  summary: "every 3 months",
  next_date: "2027-01-31",
  current_entry_id: "m1",
  last_completed_date: null,
  active: true,
  created_at: "2026-12-01T00:00:00Z",
  updated_at: "2026-12-01T00:00:00Z",
};

describe("parseInterval", () => {
  test.each([
    ["1", 1],
    ["999", 999],
    [" 12 ", 12],
    ["0", null],
    ["1000", null],
    ["1.5", null],
    ["-1", null],
    ["", null],
    ["abc", null],
    [6, 6],
  ])("%j -> %j", (v, want) => expect(parseInterval(v)).toBe(want));
});

describe("formToInput", () => {
  test("round-trips a schedule", () => {
    expect(formToInput(recurringToForm(sched))).toEqual({
      entity_id: "e1",
      name: "Replace filter",
      description: "16x25x1",
      est_cost: 25,
      interval_n: 3,
      interval_unit: "month",
      anchor: "completion",
      next_date: "2027-01-31",
      active: true,
    });
  });

  test("incomplete forms give null", () => {
    const f = emptyRecurringForm("e1", "2027-01-01");
    expect(formToInput(f)).toBeNull(); // no name
    f.name = "Test alarm";
    expect(formToInput(f)?.next_date).toBe("2027-01-01");
    expect(formToInput({ ...f, entity_id: null })).toBeNull();
    expect(formToInput({ ...f, interval_n: "0" })).toBeNull();
    expect(formToInput({ ...f, next_date: "" })).toBeNull();
    expect(formToInput({ ...f, est_cost: "-3" })).toBeNull();
    expect(formToInput({ ...f, est_cost: "" })?.est_cost).toBeNull();
  });

  test("number inputs are accepted", () => {
    const f = { ...emptyRecurringForm("e1", "2027-01-01"), name: "x", interval_n: 6, est_cost: 15 };
    expect(formToInput(f)).toMatchObject({ interval_n: 6, est_cost: 15 });
  });

  test("withActive changes only active", () => {
    expect(withActive(sched, false)).toMatchObject({ name: "Replace filter", interval_n: 3, active: false });
  });
});

describe("dueState", () => {
  test.each([
    ["2027-01-30", "overdue"],
    ["2027-01-31", "soon"],
    ["2027-02-14", "soon"],
    ["2027-02-15", "later"],
  ])("next %s on 2027-01-31 -> %s", (next, want) => {
    expect(dueState({ next_date: next, active: true }, "2027-01-31")).toBe(want);
  });

  test("paused wins", () => {
    expect(dueState({ next_date: "2020-01-01", active: false }, "2027-01-31")).toBe("paused");
  });
});

test("everyLabel picks singular or plural keys", () => {
  const t = (k: string, named?: Record<string, unknown>) => `${k}${named ? JSON.stringify(named) : ""}`;
  expect(everyLabel(t, 1, "month")).toBe('x.recurring.every_one{"unit":"x.recurring.units.month"}');
  expect(everyLabel(t, 3, "month")).toBe('x.recurring.every_n{"n":3,"unit":"x.recurring.units_plural.month"}');
});

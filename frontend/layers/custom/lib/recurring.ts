// Pure helpers for recurring maintenance (X8). Kept free of Vue so vitest covers them.
import type { XRecurring, XRecurringAnchor, XRecurringInput, XRecurringUnit } from "./api/client";
import { localDay, parseMoney } from "./projects";

export const RECURRING_UNITS: XRecurringUnit[] = ["day", "week", "month", "year"];
export const RECURRING_ANCHORS: XRecurringAnchor[] = ["completion", "fixed"];
export const MAX_INTERVAL = 999;

/** The editable fields as the form holds them (strings for inputs). */
export type RecurringForm = {
  entity_id: string | null;
  name: string;
  description: string;
  est_cost: string | number;
  interval_n: string | number;
  interval_unit: XRecurringUnit;
  anchor: XRecurringAnchor;
  next_date: string;
  active: boolean;
};

export function emptyRecurringForm(entityId: string | null = null, today = localDay()): RecurringForm {
  return {
    entity_id: entityId,
    name: "",
    description: "",
    est_cost: "",
    interval_n: "1",
    interval_unit: "month",
    anchor: "completion",
    next_date: today,
    active: true,
  };
}

export function recurringToForm(s: XRecurring): RecurringForm {
  return {
    entity_id: s.entity_id,
    name: s.name,
    description: s.description,
    est_cost: s.est_cost != null ? String(s.est_cost) : "",
    interval_n: String(s.interval_n),
    interval_unit: s.interval_unit,
    anchor: s.anchor,
    next_date: s.next_date.slice(0, 10),
    active: s.active,
  };
}

/** A whole number in 1..MAX_INTERVAL, or null. */
export function parseInterval(v: string | number): number | null {
  // <input type="number"> v-models can hand back numbers, not strings.
  const str = String(v).trim();
  if (!/^\d+$/.test(str)) return null;
  const n = Number(v);
  return n >= 1 && n <= MAX_INTERVAL ? n : null;
}

/** The request body, or null while the form is incomplete. */
export function formToInput(f: RecurringForm): XRecurringInput | null {
  const n = parseInterval(f.interval_n);
  const name = f.name.trim();
  if (!f.entity_id || !name || name.length > 255 || n === null || !f.next_date) return null;
  if (String(f.est_cost) !== "" && parseMoney(f.est_cost) === null) return null;
  return {
    entity_id: f.entity_id,
    name,
    description: f.description,
    est_cost: parseMoney(f.est_cost),
    interval_n: n,
    interval_unit: f.interval_unit,
    anchor: f.anchor,
    next_date: f.next_date,
    active: f.active,
  };
}

/** The same schedule with only `active` changed (for pause/resume). */
export function withActive(s: XRecurring, active: boolean): XRecurringInput {
  return { ...(formToInput(recurringToForm(s)) as XRecurringInput), active };
}

/** "overdue" before today, "soon" within 14 days, else "later" (active schedules only). */
export function dueState(
  s: Pick<XRecurring, "next_date" | "active">,
  today = localDay()
): "overdue" | "soon" | "later" | "paused" {
  if (!s.active) return "paused";
  const next = s.next_date.slice(0, 10);
  if (next < today) return "overdue";
  const soon = new Date(`${today}T00:00:00Z`);
  soon.setUTCDate(soon.getUTCDate() + 14);
  return next <= soon.toISOString().slice(0, 10) ? "soon" : "later";
}

/** "every month" / "every 3 months", in the UI language. */
export function everyLabel(
  t: (key: string, named?: Record<string, unknown>) => string,
  n: number,
  unit: XRecurringUnit
): string {
  return n === 1
    ? t("x.recurring.every_one", { unit: t(`x.recurring.units.${unit}`) })
    : t("x.recurring.every_n", { n, unit: t(`x.recurring.units_plural.${unit}`) });
}

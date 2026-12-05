// Pure logic of the house page and the Gibson themes (TASKS H2, H5). No Vue, so it is unit-tested.
import type { XProject, XRecurring } from "./api/client";
import { toDateInput } from "./projects";

// ---- House style (H2) ----------------------------------------------------------------------
export type HouseStyle = "light" | "night" | "off";

export const HOUSE_THEMES: Record<Exclude<HouseStyle, "off">, string> = {
  light: "gibson",
  night: "gibson-night",
};

/** The theme upstream ships as default; "Off" falls back to it when nothing was saved. */
export const DEFAULT_THEME = "homebox";

export function houseStyleOf(theme: string | null | undefined): HouseStyle {
  if (theme === HOUSE_THEMES.light) return "light";
  if (theme === HOUSE_THEMES.night) return "night";
  return "off";
}

/**
 * The theme to apply for a style, and the theme to remember for "Off".
 * Turning the house style on remembers the theme in use; switching between Light and Night keeps
 * what was remembered; Off restores it.
 */
export function applyHouseStyle(
  style: HouseStyle,
  current: string | null | undefined,
  saved: string | null | undefined
): { theme: string; saved: string | null } {
  const cur = current || DEFAULT_THEME;
  if (style === "off") {
    if (houseStyleOf(cur) === "off") return { theme: cur, saved: null };
    return { theme: saved && houseStyleOf(saved) === "off" ? saved : DEFAULT_THEME, saved: null };
  }
  const keep = houseStyleOf(cur) === "off" ? cur : saved || DEFAULT_THEME;
  return { theme: HOUSE_THEMES[style], saved: keep };
}

// ---- Dates -----------------------------------------------------------------------------------
function dayNumber(ymd: string): number {
  const [y, m, d] = ymd.split("-").map(Number);
  return Math.round(Date.UTC(y!, m! - 1, d!) / 86_400_000);
}

/** Whole days from `today` to `date` (both "YYYY-MM-DD"); negative when past. */
export function daysUntil(date: string, today: string): number {
  return dayNumber(date) - dayNumber(today);
}

// ---- Countdown (H5) --------------------------------------------------------------------------
export type Countdown = { project: XProject; date: string; days: number; percent: number };

/** Statuses that count as "coming up": work that is planned or under way. Ideas, on-hold, done and
 *  cancelled projects are left out even when they carry a target date. */
export const ACTIVE_STATUSES: ReadonlySet<XProject["status"]> = new Set(["planning", "in_progress"]);

/** Active projects with a target date, nearest first (overdue ones lead). */
export function countdowns(projects: XProject[], today: string, limit = 4): Countdown[] {
  return projects
    .filter(p => ACTIVE_STATUSES.has(p.status) && !!toDateInput(p.target_date))
    .map(p => {
      const date = toDateInput(p.target_date);
      const { done, total } = p.progress;
      return { project: p, date, days: daysUntil(date, today), percent: total ? Math.round((done / total) * 100) : 0 };
    })
    .sort((a, b) => a.days - b.days || a.project.name.localeCompare(b.project.name))
    .slice(0, limit);
}

// ---- Season (H5) -----------------------------------------------------------------------------
export type MonthGroup = { key: string; overdue: boolean; items: XRecurring[] };

/**
 * Active schedules due within `days` of today, grouped by month ("YYYY-MM"). Overdue ones come
 * first in their own group (key "overdue").
 */
export function upcomingByMonth(schedules: XRecurring[], today: string, days = 90): MonthGroup[] {
  const due = schedules
    .filter(s => s.active && !!s.next_date && daysUntil(s.next_date, today) <= days)
    .sort((a, b) => a.next_date.localeCompare(b.next_date) || a.name.localeCompare(b.name));
  const groups: MonthGroup[] = [];
  for (const s of due) {
    const overdue = daysUntil(s.next_date, today) < 0;
    const key = overdue ? "overdue" : s.next_date.slice(0, 7);
    let g = groups.find(x => x.key === key);
    if (!g) {
      g = { key, overdue, items: [] };
      groups.push(g);
    }
    g.items.push(s);
  }
  return groups;
}

// ---- Profile (H5) ----------------------------------------------------------------------------
export type FieldLike = { name: string; type: string; textValue: string; numberValue: number; booleanValue: boolean };
export type Fact = { label: string; value: string };

/** The house item's custom fields as label/value tiles; empty text fields are left out. */
export function factsFromFields(fields: FieldLike[] | null | undefined, yes = "Yes", no = "No"): Fact[] {
  const out: Fact[] = [];
  for (const f of fields ?? []) {
    const label = f.name.trim();
    if (!label) continue;
    let value: string;
    if (f.type === "boolean") value = f.booleanValue ? yes : no;
    else if (f.type === "number") value = String(f.numberValue);
    else value = (f.textValue ?? "").trim();
    if (value) out.push({ label, value });
  }
  return out;
}

// ---- Floors (H5) -----------------------------------------------------------------------------
export type TreeNode = { id: string; name: string; type: string; children: TreeNode[] };
export type Floor = { id: string; name: string; rooms: Array<{ id: string; name: string }>; items: number };

function countItems(n: TreeNode): number {
  let c = 0;
  for (const ch of n.children ?? []) c += (ch.type === "item" ? 1 : 0) + countItems(ch);
  return c;
}

/** Top-level locations as floors: their direct sub-locations as rooms, and every item below them. */
export function floorsFromTree(tree: TreeNode[] | null | undefined): Floor[] {
  return (tree ?? [])
    .filter(n => n.type === "location")
    .map(n => ({
      id: n.id,
      name: n.name,
      rooms: (n.children ?? []).filter(c => c.type === "location").map(c => ({ id: c.id, name: c.name })),
      items: countItems(n),
    }));
}

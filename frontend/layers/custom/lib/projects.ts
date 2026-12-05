// Pure helpers shared by the Projects UI (pages, cards, and the P4 item tab).
import type { XProject, XProjectSort, XProjectStatus, XProjectStep, XStepStatus } from "./api/client";

export const PROJECT_STATUSES: XProjectStatus[] = ["idea", "planning", "in_progress", "on_hold", "done", "cancelled"];
export const STEP_STATUSES: XStepStatus[] = ["todo", "doing", "blocked", "done", "skipped"];

/** "2027-03-14" or "2027-03-14T00:00:00Z" -> "2027-03-14" (for <input type=date>); null -> "". */
export function toDateInput(v: string | null | undefined): string {
  if (!v || v.startsWith("0001-01-01")) return "";
  return v.slice(0, 10);
}

/** "" -> null, otherwise the date string. */
export function fromDateInput(v: string): string | null {
  return v ? v : null;
}

/** "" or non-numeric/negative -> null. */
export function parseMoney(v: string | number | null | undefined): number | null {
  if (v === null || v === undefined || v === "") return null;
  const n = typeof v === "number" ? v : Number(v);
  return Number.isFinite(n) && n >= 0 ? n : null;
}

/** Plain currency formatting; pages use `useMoney()` so the group's configured currency applies. */
export function formatMoney(n: number | null | undefined, currency = "USD"): string {
  const code = /^[A-Za-z]{3}$/.test(currency) ? currency.toUpperCase() : "USD";
  return new Intl.NumberFormat(undefined, { style: "currency", currency: code }).format(n ?? 0);
}

/**
 * Returns the URL only when it is http(s); anything else (javascript:, data:, ...) is
 * rejected so a user-supplied step link can never become an active href.
 */
export function safeHttpUrl(v: string | null | undefined): string | null {
  if (!v) return null;
  try {
    const u = new URL(v.trim());
    return u.protocol === "http:" || u.protocol === "https:" ? u.toString() : null;
  } catch {
    return null;
  }
}

/** The viewer's calendar date as "YYYY-MM-DD" (not the UTC date, which is a day ahead in US evenings). */
export function localDay(d: Date = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function isStepFinished(s: Pick<XProjectStep, "status">): boolean {
  return s.status === "done" || s.status === "skipped";
}

// Progress and costs come from the server (progress, est_cost_total, actual_cost_total,
// all_steps_complete), so the board, the detail page and API clients always agree.

export function projectProgress(p: Pick<XProject, "progress">): { done: number; total: number; percent: number } {
  const { done, total } = p.progress;
  return { done, total, percent: total === 0 ? 0 : Math.round((done / total) * 100) };
}

export function projectCosts(p: Pick<XProject, "est_cost_total" | "actual_cost_total" | "budget">): {
  estimated: number;
  actual: number;
  budget: number | null;
  overBudget: boolean;
} {
  return {
    estimated: p.est_cost_total,
    actual: p.actual_cost_total,
    budget: p.budget,
    overBudget: p.budget !== null && p.actual_cost_total > p.budget,
  };
}

/** True when every step is done or skipped (and there is at least one) but the project is still open. */
export function shouldPromptDone(p: Pick<XProject, "all_steps_complete" | "status">): boolean {
  return p.all_steps_complete && p.status !== "done" && p.status !== "cancelled";
}

export const PROJECT_SORTS: XProjectSort[] = ["priority", "target_date", "updated", "name", "created"];
/** The board's default order (urgent first), which is not the API's default (newest first). */
export const DEFAULT_BOARD_SORT: XProjectSort = "priority";

export type BoardQuery = { q: string; statuses: XProjectStatus[]; sort: XProjectSort };

type RouteQuery = Record<string, string | null | Array<string | null> | undefined>;

function first(v: RouteQuery[string]): string {
  return (Array.isArray(v) ? v[0] : v) ?? "";
}

/** Reads the board's filters from the URL query (?q=&status=a,b&sort=), dropping junk. */
export function parseBoardQuery(query: RouteQuery): BoardQuery {
  const statuses = first(query.status)
    .split(",")
    .filter((s): s is XProjectStatus => (PROJECT_STATUSES as string[]).includes(s));
  const sort = first(query.sort);
  return {
    q: first(query.q),
    statuses: [...new Set(statuses)],
    sort: (PROJECT_SORTS as string[]).includes(sort) ? (sort as XProjectSort) : DEFAULT_BOARD_SORT,
  };
}

/** The URL query for a board state; defaults are left out so a plain /x/projects stays clean. */
export function boardQueryToRoute(b: BoardQuery): Record<string, string> {
  const out: Record<string, string> = {};
  if (b.q.trim()) out.q = b.q.trim();
  if (b.statuses.length) out.status = PROJECT_STATUSES.filter(s => b.statuses.includes(s)).join(",");
  if (b.sort !== DEFAULT_BOARD_SORT) out.sort = b.sort;
  return out;
}

/** Groups projects into status columns, keeping the order they arrive in (the server sorts). */
export function groupByStatus(projects: XProject[]): Record<XProjectStatus, XProject[]> {
  const out = Object.fromEntries(PROJECT_STATUSES.map(s => [s, [] as XProject[]])) as Record<
    XProjectStatus,
    XProject[]
  >;
  for (const p of projects) out[p.status]?.push(p);
  return out;
}

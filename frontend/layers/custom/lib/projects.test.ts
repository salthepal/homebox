import { describe, expect, test } from "vitest";
import type { XProject } from "./api/client";
import {
  boardQueryToRoute,
  formatMoney,
  groupByStatus,
  localDay,
  parseBoardQuery,
  projectCosts,
  projectProgress,
  safeHttpUrl,
  shouldPromptDone,
} from "./projects";

describe("safeHttpUrl", () => {
  test("allows http and https", () => {
    expect(safeHttpUrl("https://example.com/a?b=1")).toBe("https://example.com/a?b=1");
    expect(safeHttpUrl("http://example.com")).toBe("http://example.com/");
  });

  test.each([
    "javascript:alert(1)",
    "JaVaScRiPt:alert(1)",
    "data:text/html,<script>1</script>",
    "vbscript:x",
    "//evil.example",
    "not a url",
    "",
    "  ",
  ])("rejects %j", v => {
    expect(safeHttpUrl(v)).toBeNull();
  });

  test("null and undefined", () => {
    expect(safeHttpUrl(null)).toBeNull();
    expect(safeHttpUrl(undefined)).toBeNull();
  });
});

describe("projectProgress", () => {
  test("uses the server's counts", () => {
    expect(projectProgress({ progress: { done: 1, total: 4 } })).toEqual({ done: 1, total: 4, percent: 25 });
    expect(projectProgress({ progress: { done: 2, total: 3 } }).percent).toBe(67);
  });

  test("empty project", () => {
    expect(projectProgress({ progress: { done: 0, total: 0 } })).toEqual({ done: 0, total: 0, percent: 0 });
  });
});

describe("projectCosts", () => {
  const p = (actual: number, budget: number | null) =>
    ({ est_cost_total: 10, actual_cost_total: actual, budget }) as Pick<
      XProject,
      "est_cost_total" | "actual_cost_total" | "budget"
    >;
  test("over budget only when actual exceeds a set budget", () => {
    expect(projectCosts(p(12, 10)).overBudget).toBe(true);
    expect(projectCosts(p(10, 10)).overBudget).toBe(false);
    expect(projectCosts(p(1e6, null)).overBudget).toBe(false);
    expect(projectCosts(p(5, 10))).toEqual({ estimated: 10, actual: 5, budget: 10, overBudget: false });
  });
});

describe("shouldPromptDone", () => {
  test("only for open projects whose steps are all finished", () => {
    expect(shouldPromptDone({ all_steps_complete: true, status: "in_progress" })).toBe(true);
    expect(shouldPromptDone({ all_steps_complete: true, status: "done" })).toBe(false);
    expect(shouldPromptDone({ all_steps_complete: true, status: "cancelled" })).toBe(false);
    expect(shouldPromptDone({ all_steps_complete: false, status: "planning" })).toBe(false);
  });
});

describe("formatMoney", () => {
  test("uses the given currency and falls back to USD for junk", () => {
    expect(formatMoney(12.5, "EUR")).toContain("12.50");
    expect(formatMoney(12.5, "EUR")).toContain("€");
    expect(formatMoney(12.5, "nope")).toContain("$");
    expect(formatMoney(null)).toContain("0.00");
  });
});

describe("localDay", () => {
  test("uses local date parts, zero-padded", () => {
    expect(localDay(new Date(2026, 0, 5, 23, 59))).toBe("2026-01-05");
    expect(localDay(new Date(2026, 11, 31, 0, 1))).toBe("2026-12-31");
  });
});

describe("board query", () => {
  test("parses and drops junk", () => {
    expect(parseBoardQuery({})).toEqual({ q: "", statuses: [], sort: "priority" });
    expect(parseBoardQuery({ q: "attic", status: "done,nope,idea,done", sort: "name" })).toEqual({
      q: "attic",
      statuses: ["done", "idea"],
      sort: "name",
    });
    expect(parseBoardQuery({ sort: "random", status: ["planning"] })).toEqual({
      q: "",
      statuses: ["planning"],
      sort: "priority",
    });
  });

  test("round-trips and leaves defaults out", () => {
    expect(boardQueryToRoute({ q: "  ", statuses: [], sort: "priority" })).toEqual({});
    const route = boardQueryToRoute({ q: " fan ", statuses: ["done", "idea"], sort: "updated" });
    expect(route).toEqual({ q: "fan", status: "idea,done", sort: "updated" });
    expect(parseBoardQuery(route)).toEqual({ q: "fan", statuses: ["idea", "done"], sort: "updated" });
  });
});

describe("groupByStatus", () => {
  test("keeps the server's order within each column", () => {
    const ps = [
      { id: "1", status: "idea", priority: 0, name: "b" },
      { id: "2", status: "done", priority: 3, name: "a" },
      { id: "3", status: "idea", priority: 3, name: "a" },
    ] as unknown as XProject[];
    const g = groupByStatus(ps);
    expect(g.idea.map(p => p.id)).toEqual(["1", "3"]);
    expect(g.done.map(p => p.id)).toEqual(["2"]);
    expect(g.planning).toEqual([]);
  });
});

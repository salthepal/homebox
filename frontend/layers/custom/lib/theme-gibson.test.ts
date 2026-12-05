// Guards the Gibson themes (TASKS H1): every color variable upstream's :root defines is set, and
// text/background pairs meet WCAG AA. If upstream adds a variable, this fails instead of the theme
// silently inheriting upstream's default color for it.
import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, test } from "vitest";

const frontend = path.resolve(__dirname, "../../..");
const upstreamCss = readFileSync(path.join(frontend, "assets/css/main.css"), "utf8");
const ourCss = readFileSync(path.join(__dirname, "../assets/css/x-theme-gibson.css"), "utf8");

function block(css: string, selector: string): Record<string, string> {
  const start = css.indexOf(selector + " {");
  if (start < 0) throw new Error(`no block ${selector}`);
  const body = css.slice(css.indexOf("{", start) + 1, css.indexOf("}", start));
  const vars: Record<string, string> = {};
  for (const m of body.matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) vars[m[1]!] = m[2]!.trim();
  return vars;
}

// HSL triple "h s% l%" -> relative luminance (WCAG 2.x).
function luminance(hsl: string): number {
  const [h, s, l] = hsl.replace(/%/g, "").split(/\s+/).map(Number) as [number, number, number];
  const sat = s / 100;
  const lig = l / 100;
  const k = (n: number) => (n + h / 30) % 12;
  const a = sat * Math.min(lig, 1 - lig);
  const f = (n: number) => lig - a * Math.max(-1, Math.min(k(n) - 3, Math.min(9 - k(n), 1)));
  const lin = (c: number) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
  return 0.2126 * lin(f(0)) + 0.7152 * lin(f(8)) + 0.0722 * lin(f(4));
}

function contrast(a: string, b: string): number {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p) as [number, number];
  return (x + 0.05) / (y + 0.05);
}

const PAIRS: Array<[string, string]> = [
  ["--foreground", "--background"],
  ["--card-foreground", "--card"],
  ["--popover-foreground", "--popover"],
  ["--primary-foreground", "--primary"],
  ["--secondary-foreground", "--secondary"],
  ["--accent-foreground", "--accent"],
  ["--muted-foreground", "--muted"],
  ["--muted-foreground", "--background"],
  ["--destructive-foreground", "--destructive"],
  ["--sidebar-foreground", "--sidebar-background"],
  ["--sidebar-primary-foreground", "--sidebar-primary"],
  ["--sidebar-accent-foreground", "--sidebar-accent"],
];

const upstreamVars = Object.keys(block(upstreamCss, ":root,.homebox"));

test("upstream's :root block was found", () => {
  expect(upstreamVars.length).toBeGreaterThan(20);
});

describe.each([".theme-gibson", ".theme-gibson-night"])("%s", selector => {
  const vars = block(ourCss, selector);

  test("defines every upstream variable", () => {
    expect(upstreamVars.filter(v => !(v in vars))).toEqual([]);
  });

  test.each(PAIRS)("%s on %s meets AA", (fg, bg) => {
    expect(contrast(vars[fg]!, vars[bg]!)).toBeGreaterThanOrEqual(4.5);
  });

  test("primary is visible as a fill on the background (3:1, non-text)", () => {
    expect(contrast(vars["--primary"]!, vars["--background"]!)).toBeGreaterThanOrEqual(3);
  });
});

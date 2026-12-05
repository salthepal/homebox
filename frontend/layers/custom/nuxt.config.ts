import { fileURLToPath } from "node:url";
import { defineNuxtConfig } from "nuxt/config";

// Fork-only Nuxt layer (.fork/PLAN.md §3). Nuxt auto-registers every ~~/layers/* directory,
// so frontend/nuxt.config.ts stays untouched. Components are not auto-imported upstream
// (components.dirs: []), so import everything explicitly.

const here = (p: string) => fileURLToPath(new URL(p, import.meta.url));
const upstreamRoot = here("../../"); // frontend/, with a trailing slash

// Build-time overrides (TASKS H6): upstream files are left as they are and keep compiling; only the
// module an import resolves to, or the component a route renders, changes. Listed in
// .fork/manifest.json ("overrides") and PLAN §4. On rebase, check that these upstream paths still exist.
//  - upstream component (path relative to frontend/) -> our replacement
const componentOverrides: Record<string, string> = {
  "components/App/Logo.vue": here("./components/overrides/AppLogo.vue"),
  "components/App/HeaderText.vue": here("./components/overrides/AppHeaderText.vue"),
};
//  - upstream route path -> our page component
const pageOverrides: Record<string, string> = {
  "/home": here("./components/overrides/HomePage.vue"),
};

export default defineNuxtConfig({
  // The "Gibson" house themes (TASKS H1, H3). Layer CSS is appended after upstream's main.css.
  css: [here("./assets/css/x-theme-gibson.css")],

  hooks: {
    "pages:extend"(pages) {
      for (const page of pages) {
        const file = pageOverrides[page.path];
        if (file) page.file = file;
      }
    },
  },

  vite: {
    plugins: [
      {
        name: "x-component-overrides",
        enforce: "pre",
        async resolveId(source, importer, options) {
          if (!importer || importer.includes("/layers/custom/")) return null;
          const key = Object.keys(componentOverrides).find(k => source.endsWith(k));
          if (!key) return null;
          // Only redirect imports that land on upstream's own file (e.g. `~/components/App/Logo.vue`).
          const resolved = await this.resolve(source, importer, { ...options, skipSelf: true });
          if (!resolved || resolved.id.split("?")[0] !== upstreamRoot + key) return null;
          return componentOverrides[key]!;
        },
      },
    ],
  },
});

import { fileURLToPath } from "node:url";
import { defineNuxtConfig } from "nuxt/config";

// Fork Nuxt layer (.fork/PLAN.md §3). Nuxt auto-registers every ~~/layers/* directory.
// Components are not auto-imported (components.dirs: []), so import everything explicitly.
export default defineNuxtConfig({
  // The "Gibson" house themes (TASKS H1, H3). Layer CSS is appended after upstream's main.css.
  css: [fileURLToPath(new URL("./assets/css/x-theme-gibson.css", import.meta.url))],
});

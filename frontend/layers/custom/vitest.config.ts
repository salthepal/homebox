// Unit tests of the custom layer only (no API server, unlike upstream's test/vitest.config.ts).
// Run from frontend/: pnpm exec vitest --run --config layers/custom/vitest.config.ts
import path from "node:path";
import { defineConfig } from "vitest/config";

const frontend = path.resolve(__dirname, "../..");

export default defineConfig({
  test: {
    root: __dirname,
    include: ["**/*.test.ts"],
  },
  resolve: {
    alias: {
      "@": frontend,
      "~": frontend,
      "~~": frontend,
    },
  },
});

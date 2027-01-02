import solid from "vite-plugin-solid";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [solid()],
  test: {
    environment: "node",
    include: ["**/*.test.ts", "apps/browser/extension/tests/*.ts"],
    includeSource: [
      "{desktop/src,ui-kit,apps/*/ui,apps/editor/gui/frontend}/**/*.{ts,tsx}",
    ],
  },
});

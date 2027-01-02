import solid from "vite-plugin-solid";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [solid()],
  test: {
    environment: "node",
    // 全部の字の幅を表と比べるテストは、混んだ機械では、既定の 5 秒を超える
    testTimeout: 60_000,
    // 複数の部品をつなぐテストと、ソースを読む検査（tools/checks）。単体テストは、コードと同じファイルにある（includeSource）
    include: [
      "{app/desktop,pane-apps}/**/tests/**/*.ts",
      "tools/checks/window/*.ts",
    ],
    exclude: [
      "**/node_modules/**",
      "**/tests/support/**",
      "tools/checks/window/files.ts",
    ],
    includeSource: [
      "{app/desktop/src,support/ui,pane-apps/*/ui,pane-apps/editor/gui/frontend}/**/*.{ts,tsx}",
    ],
  },
});

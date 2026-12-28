// Storybook の設定（#314）。Window の画面（ui/gui/src/）と ui-kit/ の部品を、Tauri も kisui serve も無しに、ふつうのブラウザで 1 つずつ出す。
// 動かし方・stories の足し方・外への頼みの差し替え方は docs/design/storybook.md。
// Vite の設定は根の vite.config.ts をそのまま読む（Solid の変換と、@fontsource の woff を落とす処理を、アプリと同じにする）。
// ただし server・root・build は Storybook が自分の値に置き換える（tauri dev の固定ポート 1420 は使わない）。
import type { StorybookConfig } from "storybook-solidjs-vite";

import { CSS_TARGET } from "../vite.config.ts";

const config: StorybookConfig = {
  framework: "storybook-solidjs-vite",
  // stories は部品の隣に置く（docs/design/frontend-structure.md の「部品をどこに置くか」）
  stories: [
    "../ui/gui/src/**/*.stories.tsx",
    "../ui-kit/**/*.stories.tsx",
    "../apps/{browser,db,editor/ui/gui/frontend,media,terminal}/**/*.stories.tsx",
  ],
  // 外のサービスに使い方を送らない
  core: { disableTelemetry: true },
  viteFinal: (config) => ({
    ...config,
    build: { ...config.build, cssTarget: CSS_TARGET },
  }),
};

export default config;

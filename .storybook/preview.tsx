// どの story にも効く設定（#314）。アプリと同じ色（theme.css・tokens.css）と字（fonts.ts）を読み、文は翻訳の表（app/desktop/src/i18n/）で引く。
// 言語は上の道具の「Language」で en と ja を切り替える。
import { FORCE_REMOUNT } from "storybook/internal/core-events";
import { addons } from "storybook/preview-api";
import { createEffect } from "solid-js";
import { createDecorator, type Preview } from "storybook-solidjs-vite";

import { isLang, lang, setLang } from "../app/desktop/src/i18n/index.ts";
import "#support/ui/styles/theme.css";
import "#support/ui/styles/tokens.css";
import "#support/ui/styles/base.css";
import "#support/ui/styles/focus.css";
import "#support/ui/styles/fonts.ts";
import "../app/desktop/src/views/modules/window_ground/window_ground.css";
import { holdKeys } from "../app/desktop/src/panes/create_pane_focus.ts";
import { setDialogKeys } from "#support/ui/behaviors/dialog_keys.ts";
import "./preview.css";

// アプリの起動（app/desktop/src/index.tsx）と同じ：Dialog を閉じた後のキーの戻し方
setDialogKeys(holdKeys);

// 文（T）は、部品を作ったときの言語で引く（アプリでは起動のあとに言語は変わらない）。
// そこで言語が変わったら、言語を選び直してから story を作り直させる（道具の「Remount」と同じ知らせ）
const withLang = createDecorator((Story, context) => {
  const want = isLang(context.globals.lang) ? context.globals.lang : "en";
  if (want !== lang()) {
    setLang(want);
    document.documentElement.lang = lang();
    addons.getChannel().emit(FORCE_REMOUNT, { storyId: context.id });
  }
  return Story();
});

// 外観（ライト・ダーク）。アプリでは Mac の設定に付いて変わる（views/modules/window_ground/ground.ts）
const withAppearance = createDecorator((Story, context) => {
  createEffect(() => {
    const root = document.documentElement;
    root.dataset.appearance = context.globals.appearance as string;
    root.dataset.ground = "image";
    root.dataset.groundTone = root.dataset.appearance;
  });
  return Story();
});

const preview: Preview = {
  globalTypes: {
    appearance: {
      description: "light / dark",
      toolbar: {
        title: "Appearance",
        icon: "mirror",
        items: [
          { value: "dark", title: "Dark" },
          { value: "light", title: "Light" },
        ],
        dynamicTitle: true,
      },
    },
    lang: {
      description: "ui-language",
      toolbar: {
        title: "Language",
        icon: "globe",
        items: [
          { value: "en", title: "English" },
          { value: "ja", title: "日本語" },
        ],
        dynamicTitle: true,
      },
    },
  },
  initialGlobals: { lang: "en", appearance: "dark" },
  decorators: [withLang, withAppearance],
  parameters: {
    // 地はアプリと同じ（preview.css）。Storybook の背景の切り替えは使わない
    backgrounds: { disable: true },
    layout: "fullscreen",
  },
};

export default preview;

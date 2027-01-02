// 内蔵ブラウザのページ（子の webview）と、画面の CSS・部品の間の決まり（apps/browser/ui/views/overlay.ts）。
// ページは画面より上に重なるので、ページの上に出すものは、自分に印（data-overlay）を付けないと、ページに隠れて見えない（#439）。
// 付け忘れは型でも部品の単体テストでも分からないので、ここで確かめる。
import { expect, it } from "vitest";

import { pageInset } from "#apps/browser/ui/views/overlay.ts";

import { read } from "./files.ts";

it.each([
  "desktop/src/views/main-window/notifications/Notices.tsx",
  "desktop/src/views/main-window/notifications/CopiedToast.tsx",
  "desktop/src/views/main-window/notifications/ScaleToast.tsx",
  "desktop/src/views/main-window/commands/LeaderMenu.tsx",
  "ui-kit/components/popup-menu/PopupMenu.tsx",
  "apps/browser/ui/views/FindBar.tsx",
])("ページの上に浮かべる %s は、data-overlay の印を付ける", (file) => {
  expect(read(file)).toMatch(/\sdata-overlay=/);
});

it("ページのまわりに CSS が塗ったままにする縁の太さ（--pane-page-inset）は、ページを置く側の macOS の値と同じ", () => {
  expect(
    /--pane-page-inset:\s*(\d+)px;/.exec(read("ui-kit/styles/tokens.css"))?.[1],
  ).toBe(String(pageInset(true)));
});

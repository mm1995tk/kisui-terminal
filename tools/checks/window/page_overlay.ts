// 内蔵ブラウザのページ（子の webview）と、画面の CSS・部品の間の決まり（pane-apps/browser/ui/views/overlay.ts）。
// ページは画面より上に重なるので、ページの上に出すものは、自分に印（data-overlay）を付けないと、ページに隠れて見えない（#439）。
// 付け忘れは型でも部品の単体テストでも分からないので、ここで確かめる。
import { expect, it } from "vitest";

import { pageInset } from "#pane-apps/browser/ui/views/overlay.ts";

import { read } from "./files.ts";

it.each([
  ["app/desktop/src/views/main_window/notifications/notice.tsx", 1],
  ["app/desktop/src/views/main_window/notifications/toast.tsx", 2], // CopiedToast・ScaleToast
  ["app/desktop/src/views/main_window/commands/leader_menu.tsx", 1],
  ["support/ui/components/popup_menu/popup_menu.tsx", 1],
  ["pane-apps/browser/ui/views/bar.tsx", 1],
])(
  "ページの上に浮かべる %s の部品（%i 個）は、data-overlay の印を付ける",
  (file, n) => {
    expect(read(file).match(/\sdata-overlay=/g)).toHaveLength(n);
  },
);

it("ページのまわりに CSS が塗ったままにする縁の太さ（--pane-page-inset）は、ページを置く側の macOS の値と同じ", () => {
  expect(
    /--pane-page-inset:\s*(\d+)px;/.exec(
      read("support/ui/styles/tokens.css"),
    )?.[1],
  ).toBe(String(pageInset(true)));
});

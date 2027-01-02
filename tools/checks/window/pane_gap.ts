// Pane のすき間・余白・角の丸みは、CSS（tokens.css）と、画面の計算（TypeScript）と、native 側（Rust）に同じ値がある。ずれたらここで落とす。
import { expect, it } from "vitest";

import { DEFAULT_PANE_GAP, PANE_RADIUS } from "#desktop/panes/gap.ts";
import {
  sidebarGap,
  windowEdge,
} from "#desktop/views/main_window/sidebar_max.ts";
import { TERM_PADDING_X } from "#support/ui/styles/mono_font.ts";
import { parseTokens } from "#support/ui/styles/tokens.ts";
import { read } from "./files.ts";

const css = parseTokens(read("support/ui/styles/tokens.css"));
const value = (name: string) => css.find((t) => t.name === name)?.value;

it("すき間の元の値は、CSS と画面の計算で同じ", () => {
  expect(value("--pane-gap")).toBe("var(--space-6)");
  expect(value("--space-6")).toBe(`${DEFAULT_PANE_GAP}px`);
});

it("面のまわりの余白と角の丸みは、CSS と画面の計算と native 側で同じ", () => {
  const px = (name: string): string | undefined => {
    const v = value(name);
    const of = /^var\((--[\w-]+)\)$/.exec(v ?? "")?.[1];
    return of ? px(of) : v;
  };
  expect(value("--window-edge")).toBe(
    "min(var(--space-8), calc(var(--pane-gap) * 2))",
  );
  expect(px("--space-8")).toBe(`${windowEdge(DEFAULT_PANE_GAP)}px`);
  expect(value("--sidebar-gap")).toBe("calc(var(--pane-gap) + var(--space-2))");
  expect(px("--space-2")).toBe(`${sidebarGap(0)}px`);
  expect(px("--radius-18")).toBe(`${PANE_RADIUS}px`);
  // 面の角は、Pane の角に、面の中の余白を足した値。クリップボードの履歴の Window の後ろに敷く面（native 側）も同じ
  expect(value("--radius-plate")).toBe(
    "calc(var(--radius-18) + var(--plate-pad))",
  );
  const rust = read("app/desktop/native/src/clipboard_popup.rs");
  expect(Number(/const CARD_RADIUS: f64 = ([\d.]+);/.exec(rust)?.[1])).toBe(
    PANE_RADIUS + parseFloat(px("--plate-pad") ?? ""),
  );
  expect(px("--popup-margin")).toBe(
    `${Number(/const MARGIN: f64 = ([1-9][\d.]*);/.exec(rust)?.[1])}px`,
  );
});

it("ターミナルの字の左右の余白は、CSS と画面の計算で同じ（ずれると、サイドバーの幅の上限で 20 列残らない。#501）", () => {
  const margin = /\.terminal-host\s*\{[^}]*?margin:\s*\d+px\s+(\d+)px/.exec(
    read("pane-apps/terminal/ui/views/terminal.css"),
  );
  expect(Number(margin?.[1])).toBe(TERM_PADDING_X);
});

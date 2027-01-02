import { expect, it } from "vitest";
import { readFileSync } from "node:fs";

import { DEFAULT_PANE_GAP, PANE_RADIUS } from "../../panes/gap.ts";
import { sidebarGap, windowEdge } from "./panes.ts";
import { parseTokens } from "#ui-kit/styles/tokens.ts";

const read = (rel: string) =>
  readFileSync(new URL(rel, import.meta.url), "utf8");

it("すき間の元の値は、CSS と画面の計算で同じ", () => {
  const css = parseTokens(read("../../../../ui-kit/styles/tokens.css"));
  const value = (name: string) => css.find((t) => t.name === name)?.value;
  expect(value("--pane-gap")).toBe("var(--space-6)");
  expect(value("--space-6")).toBe(`${DEFAULT_PANE_GAP}px`);
});

it("面のまわりの余白と角の丸みは、CSS と画面の計算と native 側で同じ", () => {
  const css = parseTokens(read("../../../../ui-kit/styles/tokens.css"));
  const value = (name: string) => css.find((t) => t.name === name)?.value;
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
  const rust = read("../../../native/src/clipboard_popup.rs");
  expect(Number(/const CARD_RADIUS: f64 = ([\d.]+);/.exec(rust)?.[1])).toBe(
    PANE_RADIUS + parseFloat(px("--plate-pad") ?? ""),
  );
  expect(px("--popup-margin")).toBe(
    `${Number(/const MARGIN: f64 = ([1-9][\d.]*);/.exec(rust)?.[1])}px`,
  );
});

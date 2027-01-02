// リサイズモード（Cmd+R / Ctrl+Shift+R。#526）で押したキーが、どの境目をどちらへ動かすか。
// キーの名前と動き（features/serve_panes/resize_keys.ts）、入るキー（コマンドの表）、Pane border の選び方（panes/border.ts）を通して確かめる。
import { describe, expect, it } from "vitest";

import {
  directionOf,
  nextBorder,
  resizeAction,
  resizeKeyName,
} from "#desktop/features/serve_panes/resize_keys.ts";
import { borderToward } from "#desktop/panes/border.ts";
import type { PaneLayout } from "#desktop/panes/tree.ts";
import { press } from "./support/keys.ts";

/** キーを押したときの動き。リサイズモードで受けないキーは undefined */
const action = (keys: string, mac = false) => {
  const name = resizeKeyName(press(keys), mac);
  return name === null ? undefined : resizeAction(name);
};

describe("リサイズモードのキー", () => {
  it("Tab で選び、= で戻し、Esc・Enter・q で出る", () => {
    expect(action("Tab")).toStrictEqual({ kind: "select", step: 1 });
    expect(action("Shift+Tab")).toStrictEqual({ kind: "select", step: -1 });
    expect(action("=")).toStrictEqual({ kind: "reset" });
    for (const k of ["Escape", "Enter", "q"])
      expect(action(k), k).toStrictEqual({ kind: "exit" });
    for (const k of ["x", "Shift+>"])
      expect(action(k), k).toStrictEqual({ kind: "none" });
  });

  it("入るときと同じキー（Mac は Cmd+R、ほかは Ctrl+Shift+R）でも出る。ほかの修飾の付いたキーは受けない", () => {
    expect(action("Cmd+r", true)).toStrictEqual({ kind: "exit" });
    expect(action("Ctrl+Shift+R")).toStrictEqual({ kind: "exit" });
    // Alt+R は、端末に渡す
    for (const k of ["Cmd+r", "Alt+r", "Ctrl+c", "Ctrl+Tab", "Shift"])
      expect(action(k), k).toBeUndefined();
    for (const k of ["Ctrl+Shift+r", "Alt+®"])
      expect(action(k, true), `Mac の ${k}`).toBeUndefined();
  });
});

describe("矢印と h j k l は、キーを向けている Pane の境目を動かす", () => {
  // 左に a、右を上下に b（上）と c（下）
  const tree: PaneLayout = {
    dir: "right",
    ratio: 0.5,
    a: { pane: "a" },
    b: { dir: "down", ratio: 0.5, a: { pane: "b" }, b: { pane: "c" } },
  };
  /** 動かす境目と向き（"b -1" の形。b は、境目の後ろ側の最初の Pane）。動かさなければ undefined */
  const moved = (pane: string, keys: string, layout: PaneLayout = tree) => {
    const a = action(keys);
    if (a?.kind !== "nudge") throw new Error(`動かすキーではない: ${keys}`);
    const to = borderToward(layout, pane, directionOf(a.axis, a.sign));
    return to && `${to.key} ${to.sign}`;
  };

  it("右下の Pane は、h と l で左右の境目、k と j で上下の境目を動かす（サイドバーではない）", () => {
    const keys = ["h", "l", "k", "j"];
    const want = ["b -1", "b 1", "c -1", "c 1"];
    expect(keys.map((k) => moved("c", k))).toStrictEqual(want);
    const arrows = ["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"];
    expect(arrows.map((k) => moved("c", k))).toStrictEqual(want);
  });

  it("その向きに境目が無いとき、Pane が 1 つだけのときは、何も動かさない", () => {
    expect(moved("a", "j")).toBeUndefined();
    expect(moved("a", "l", { pane: "a" })).toBeUndefined();
  });
});

it("Tab で選ぶ境目は、入った直後はどちら向きでもサイドバーの幅。選んだ後は順に回る", () => {
  const order = [null, "@tabs", "b", "c"];
  expect(nextBorder(order, null, 1, true)).toBeNull();
  expect(nextBorder(order, null, -1, true)).toBeNull();
  expect(nextBorder(order, null, 1, false)).toBe("@tabs");
  expect(nextBorder(order, "c", 1, false)).toBeNull();
  expect(nextBorder(order, null, -1, false)).toBe("c");
});

import { describe, expect, it } from "vitest";

import {
  dropTarget,
  insertBefore,
  workspaceAt,
  type InsertItem,
} from "./tabMoveDrag.ts";

/** 高さ 40 の行を、上端 100 から隙間なく並べる。 */
const rows = (...keys: string[]): InsertItem[] =>
  keys.map((key, i) => ({ key, top: 100 + i * 40, bottom: 140 + i * 40 }));

describe("insertBefore（Workspace switcher の、タブの行のドラッグの入る位置。#308）", () => {
  it("行の真ん中より上なら、その行の前。線はその行の上端", () => {
    expect(insertBefore(rows("a", "b", "c"), "x", 110, 0)).toStrictEqual({
      before: "a",
      y: 100,
    });
    expect(insertBefore(rows("a", "b", "c"), "x", 150, 0)).toStrictEqual({
      before: "b",
      y: 140,
    });
  });

  it("どの行の真ん中よりも下なら一番後ろ。線は最後の行の下端", () => {
    expect(insertBefore(rows("a", "b", "c"), "x", 205, 0)).toStrictEqual({
      before: null,
      y: 220,
    });
  });

  it("つかんだ行は数えない（同じワークスペースの中で動かすとき）", () => {
    expect(insertBefore(rows("a", "b", "c"), "a", 110, 0)).toStrictEqual({
      before: "b",
      y: 140,
    });
    expect(insertBefore(rows("a", "b", "c"), "c", 300, 0)).toStrictEqual({
      before: null,
      y: 180,
    });
  });

  it("行が無い（空のワークスペース）なら一番後ろ。線は列の上端", () => {
    expect(insertBefore([], "x", 500, 64)).toStrictEqual({
      before: null,
      y: 64,
    });
    expect(insertBefore(rows("x"), "x", 500, 64)).toStrictEqual({
      before: null,
      y: 64,
    });
  });
});

describe("workspaceAt（ポインタの下の、左の一覧のワークスペースの行）", () => {
  // 左の一覧は 0〜200 × 100〜180（2 行ぶん見えている）。3 行目は、一覧からはみ出して見えていない
  const listBox = { left: 0, right: 200, top: 100, bottom: 180 };
  const leftRows = ["g1", "g2", "g3"].map((gws, i) => ({
    gws,
    box: { left: 0, right: 200, top: 100 + i * 40, bottom: 140 + i * 40 },
  }));

  it("ポインタの下の行のワークスペース。行の無い所は undefined", () => {
    expect(workspaceAt(50, 110, listBox, leftRows)).toBe("g1");
    expect(workspaceAt(50, 170, listBox, leftRows)).toBe("g2");
    expect(workspaceAt(300, 110, listBox, leftRows)).toBeUndefined();
  });

  it("一覧からはみ出して見えていない行には当てない（一覧の下のボタンの位置など）", () => {
    expect(workspaceAt(50, 200, listBox, leftRows)).toBeUndefined();
  });
});

describe("dropTarget（いま離したら入る先）", () => {
  const right = { left: 220, right: 500, top: 100, bottom: 300 };
  const base = { right, tabs: rows("a", "b", "c"), self: "x", shown: "g2" };

  it("左のワークスペースの行の上なら、そのワークスペースの一番後ろ。線は出さない", () => {
    expect(dropTarget({ ...base, x: 50, y: 110, over: "g1" })).toStrictEqual({
      gws: "g1",
      before: null,
      lineY: null,
    });
  });

  it("右の列の中なら、出しているワークスペースの、ポインタの位置。線はその行の上端", () => {
    expect(
      dropTarget({ ...base, x: 300, y: 150, over: undefined }),
    ).toStrictEqual({
      gws: "g2",
      before: "b",
      lineY: 140,
    });
  });

  it("空のワークスペースの右の列にも落とせる（一番後ろ。線は列の上端）", () => {
    expect(
      dropTarget({ ...base, tabs: [], x: 300, y: 250, over: undefined }),
    ).toStrictEqual({ gws: "g2", before: null, lineY: 100 });
  });

  it("線は、右の列の見えている範囲に収める（スクロールして、行が列の外にあるとき）", () => {
    const scrolled = rows("a", "b", "c").map((r) => ({
      ...r,
      top: r.top - 55,
      bottom: r.bottom - 55,
    }));
    expect(
      dropTarget({ ...base, tabs: scrolled, x: 300, y: 101, over: undefined }),
    ).toStrictEqual({ gws: "g2", before: "b", lineY: 100 });
  });

  it("左の行の上でも右の列の中でもなければ、落とせない", () => {
    expect(dropTarget({ ...base, x: 300, y: 400, over: undefined })).toBeNull();
    expect(
      dropTarget({
        ...base,
        shown: undefined,
        x: 300,
        y: 150,
        over: undefined,
      }),
    ).toBeNull();
  });
});

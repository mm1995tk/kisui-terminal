import { describe, expect, it } from "vitest";

import {
  guideGrid,
  leftOf,
  listsOf,
  moreOf,
  popupToDismiss,
} from "./popups.ts";
import type {
  ListView,
  Popup,
  PopupName,
  SplitView,
  TextView,
} from "../../schema/wire.ts";

describe("guideGrid", () => {
  it("少なければ 1 列、多くて幅が足りれば 2 列", () => {
    expect(guideGrid(8, 1000, 800)).toStrictEqual({ cols: 1, rows: 8 });
    expect(guideGrid(9, 1000, 800)).toStrictEqual({ cols: 2, rows: 5 });
    expect(guideGrid(9, 300, 800)).toStrictEqual({ cols: 1, rows: 9 });
  });

  it("行が入りきらなければ、入る所まで列を足す", () => {
    expect(guideGrid(30, 1000, 250)).toStrictEqual({ cols: 3, rows: 10 });
    expect(guideGrid(30, 300, 100)).toStrictEqual({ cols: 3, rows: 10 });
  });
});

it("文章の一部だけを出しているときだけ、どこかを言う", () => {
  const text = (top: number, total: number): TextView => ({
    kind: "text",
    id: "",
    top,
    total,
    lines: [
      { no: 0, w: 0 },
      { no: 1, w: 0 },
    ],
  });
  expect(moreOf(text(3, 9))).toBe("5 / 9");
  expect(moreOf(text(0, 2))).toBe("");
  expect(moreOf(undefined)).toBe("");
});

it("項目の並びを、分けた中のものも、上から順に数える", () => {
  const list = (total: number): ListView => ({
    kind: "list",
    items: [],
    active: -1,
    top: 0,
    total,
  });
  const split: SplitView = {
    kind: "split",
    border: "search",
    first: list(1),
    second: { kind: "text", id: "" },
    active: 0,
  };
  expect(listsOf([list(0), split, list(2)]).map((l) => l.total)).toStrictEqual([
    0, 1, 2,
  ]);
});

it("合った所が入らない行は、合った所の少し手前から出す", () => {
  const spans = [{ s: "x".repeat(50) }, { s: "hit", bg: "match" }, { s: "yy" }];
  expect(leftOf(spans, 60)).toBe(0);
  expect(leftOf(spans, 30)).toBe(40);
  expect(leftOf([{ s: "x".repeat(50) }], 30)).toBe(0);
});

it("下の画面を押したら、一番上のポップアップを閉じる。押したことを下に渡さないものは除く", () => {
  const dismissed = (...names: PopupName[]) =>
    popupToDismiss(
      names.map((name): Popup => ({
        name,
        at: { kind: "place", place: "top" },
      })),
    );
  expect(dismissed()).toBeUndefined();
  expect(dismissed("hover", "completion")).toBe("completion");
  expect(dismissed("find")).toBe("find");
  // 状態行の所に置くものと、押した所の印は、ポップアップの上にあっても数えない
  expect(dismissed("hover", "cmdline", "point")).toBe("hover");
  expect(dismissed("hover", "trust")).toBeUndefined();
});

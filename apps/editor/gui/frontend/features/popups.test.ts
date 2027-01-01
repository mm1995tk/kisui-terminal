import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.deepEqual(guideGrid(8, 1000, 800), { cols: 1, rows: 8 });
    assert.deepEqual(guideGrid(9, 1000, 800), { cols: 2, rows: 5 });
    assert.deepEqual(guideGrid(9, 300, 800), { cols: 1, rows: 9 });
  });

  it("行が入りきらなければ、入る所まで列を足す", () => {
    assert.deepEqual(guideGrid(30, 1000, 250), { cols: 3, rows: 10 });
    assert.deepEqual(guideGrid(30, 300, 100), { cols: 3, rows: 10 });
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
  assert.equal(moreOf(text(3, 9)), "5 / 9");
  assert.equal(moreOf(text(0, 2)), "");
  assert.equal(moreOf(undefined), "");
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
  assert.deepEqual(
    listsOf([list(0), split, list(2)]).map((l) => l.total),
    [0, 1, 2],
  );
});

it("合った所が入らない行は、合った所の少し手前から出す", () => {
  const spans = [{ s: "x".repeat(50) }, { s: "hit", bg: "match" }, { s: "yy" }];
  assert.equal(leftOf(spans, 60), 0);
  assert.equal(leftOf(spans, 30), 40);
  assert.equal(leftOf([{ s: "x".repeat(50) }], 30), 0);
});

it("下の画面を押したら、一番上のポップアップを閉じる。押したことを下に渡さないものは除く", () => {
  const dismissed = (...names: PopupName[]) =>
    popupToDismiss(
      names.map((name): Popup => ({
        name,
        at: { kind: "place", place: "top" },
      })),
    );
  assert.equal(dismissed(), undefined);
  assert.equal(dismissed("hover", "completion"), "completion");
  assert.equal(dismissed("find"), "find");
  // 状態行の所に置くものと、押した所の印は、ポップアップの上にあっても数えない
  assert.equal(dismissed("hover", "cmdline", "point"), "hover");
  assert.equal(dismissed("hover", "trust"), undefined);
});

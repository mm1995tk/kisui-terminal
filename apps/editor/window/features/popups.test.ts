import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { hintParts, keyGrid, leftOf, popupToDismiss } from "./popups.ts";
import type { Popup, PopupName } from "./wire.ts";

const items = (n: number, name = "save file") =>
  Array.from({ length: n }, () => ({ key: "w", label: [{ s: name }] }));

describe("keyGrid", () => {
  it("少なければ 1 列、名前を切らずに入れば 2 列", () => {
    assert.equal(keyGrid(items(5), 100, 40).cols, 1);
    assert.deepEqual(keyGrid(items(7), 100, 40), {
      cols: 2,
      rows: 4,
      keyW: 1,
      cellW: 11,
    });
    assert.equal(keyGrid(items(7), 50, 40).cols, 1);
  });

  it("行が入りきらなければ、名前を切ってでも列を足す", () => {
    const g = keyGrid(items(30, "a".repeat(40)), 80, 11);
    assert.deepEqual([g.cols, g.rows, g.cellW], [3, 10, 24]);
  });
});

it("合った所が入らない行は、合った所の少し手前から出す", () => {
  const spans = [{ s: "x".repeat(50) }, { s: "hit", bg: "match" }, { s: "yy" }];
  assert.equal(leftOf(spans, 60), 0);
  assert.equal(leftOf(spans, 30), 40);
  assert.equal(leftOf([{ s: "x".repeat(50) }], 30), 0);
});

it("案内を、名前とキーに分ける", () => {
  assert.deepEqual(hintParts("close: Esc  zoom: K  more"), [
    { name: "close", key: "Esc" },
    { name: "zoom", key: "K" },
    { name: "more", key: "" },
  ]);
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

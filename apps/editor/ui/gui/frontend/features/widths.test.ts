// 幅の数え方が、shj と同じか。表（widths.json）は、shj の側のテスト（apps/editor/internal/core/internal/screen/cells/widths_test.go）が書き出す。
import assert from "node:assert/strict";
import { it } from "node:test";

import widths from "../../../../internal/core/internal/screen/cells/widths.json" with { type: "json" };
import { runsOf, widthOf } from "./cells.ts";

/** 字の割り当ての無い面（表では、どちらの並びにも無い）は飛ばす */
const LAST = 0x3ffff;
const TAGS = [0xe0000, 0xe0fff] as const;

it("どの 1 文字も、shj の表の幅になる", () => {
  const want = new Uint8Array(0x110000).fill(1);
  for (const [w, list] of [
    [0, widths.zero],
    [2, widths.wide],
  ] as const)
    for (const r of list) {
      const [from, to = from] = r.split("-").map((x) => parseInt(x, 16));
      want.fill(w, from, to! + 1);
    }
  const wrong: string[] = [];
  for (let c = 0xa0; c < want.length; c++) {
    if (c >= 0xd800 && c <= 0xdfff) continue;
    if (c > LAST && (c < TAGS[0] || c > TAGS[1])) continue;
    const got = widthOf(String.fromCodePoint(c));
    if (got !== want[c]) wrong.push(`${c.toString(16)}: ${got}`);
  }
  assert.deepEqual(wrong, []);
});

it("記号・絵文字・結合した字の並びも、shj と同じ幅になる", () => {
  for (const [s, w] of Object.entries(widths.texts)) {
    assert.equal(widthOf(s), w, s);
    assert.equal(
      runsOf(s).reduce((n, r) => n + r.w, 0),
      w,
      s,
    );
  }
});

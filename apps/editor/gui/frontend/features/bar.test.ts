import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { fitBar } from "./bar.ts";
import type { Bar } from "../../schema/wire.ts";

const text = (b: Bar, w: number) => {
  const { left, right } = fitBar(b, w);
  const all = (ss: { s: string }[]) => ss.map((s) => s.s).join("|");
  return [all(left), all(right)];
};
const bar = (b: Partial<Bar>): Bar => ({
  left: [],
  bg: "tab.bg",
  shrink: -1,
  ...b,
});

describe("fitBar", () => {
  it("入れば、そのまま", () => {
    const b = bar({ left: [{ s: "name" }], right: [{ s: "12:3" }] });
    assert.deepEqual(text(b, 20), ["name", "12:3"]);
  });

  it("隣に 8 桁残らなければ、先頭の押せる印を出さない", () => {
    const b = bar({ left: [{ s: "[c]", do: "copy" }, { s: "a.go" }] });
    assert.deepEqual(text(b, 11), ["[c]|a.go", ""]);
    assert.deepEqual(text(b, 10), ["a.go", ""]);
  });

  it("短い形があれば、それに替える", () => {
    const b = bar({ left: [{ s: "viewed 1/20" }], short: [{ s: "1/20" }] });
    assert.deepEqual(text(b, 11), ["viewed 1/20", ""]);
    assert.deepEqual(text(b, 10), ["1/20", ""]);
  });

  it("続きを切り、縮めてよいものを「…」で縮める", () => {
    const b = bar({
      left: [{ s: "long-name.go" }, { s: " +1" }],
      tail: [{ s: " note" }],
      right: [{ s: "R" }],
      shrink: 0,
    });
    assert.deepEqual(text(b, 18), ["long-name.go| +1| n", "R"]);
    assert.deepEqual(text(b, 10), ["long-…| +1", "R"]);
  });

  it("右端のものは、give のとおりに切るか、出さない", () => {
    const b = bar({
      left: [{ s: "name" }],
      right: [{ s: "12345" }],
      shrink: 0,
    });
    assert.deepEqual(text({ ...b, give: "cut" }, 3), ["", "123"]);
    assert.deepEqual(text({ ...b, give: "hide" }, 9), ["name", ""]);
    assert.deepEqual(text({ ...b, give: "hide" }, 10), ["name", "12345"]);
  });

  it("何も縮められなければ、後ろから切る。全角の途中では切らない", () => {
    assert.deepEqual(text(bar({ left: [{ s: "日本" }, { s: "ab" }] }), 3), [
      "日",
      "",
    ]);
  });
});

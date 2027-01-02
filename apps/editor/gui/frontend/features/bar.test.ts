import { describe, expect, it } from "vitest";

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
    expect(text(b, 20)).toStrictEqual(["name", "12:3"]);
  });

  it("隣に 8 桁残らなければ、先頭の押せる印を出さない", () => {
    const b = bar({ left: [{ s: "[c]", do: "copy" }, { s: "a.go" }] });
    expect(text(b, 11)).toStrictEqual(["[c]|a.go", ""]);
    expect(text(b, 10)).toStrictEqual(["a.go", ""]);
  });

  it("短い形があれば、それに替える", () => {
    const b = bar({ left: [{ s: "viewed 1/20" }], short: [{ s: "1/20" }] });
    expect(text(b, 11)).toStrictEqual(["viewed 1/20", ""]);
    expect(text(b, 10)).toStrictEqual(["1/20", ""]);
  });

  it("続きを切り、縮めてよいものを「…」で縮める", () => {
    const b = bar({
      left: [{ s: "long-name.go" }, { s: " +1" }],
      tail: [{ s: " note" }],
      right: [{ s: "R" }],
      shrink: 0,
    });
    expect(text(b, 18)).toStrictEqual(["long-name.go| +1| n", "R"]);
    expect(text(b, 10)).toStrictEqual(["long-…| +1", "R"]);
  });

  it("右端のものは、give のとおりに切るか、出さない", () => {
    const b = bar({
      left: [{ s: "name" }],
      right: [{ s: "12345" }],
      shrink: 0,
    });
    expect(text({ ...b, give: "cut" }, 3)).toStrictEqual(["", "123"]);
    expect(text({ ...b, give: "hide" }, 9)).toStrictEqual(["name", ""]);
    expect(text({ ...b, give: "hide" }, 10)).toStrictEqual(["name", "12345"]);
  });

  it("何も縮められなければ、後ろから切る。全角の途中では切らない", () => {
    expect(text(bar({ left: [{ s: "日本" }, { s: "ab" }] }), 3)).toStrictEqual([
      "日",
      "",
    ]);
  });
});

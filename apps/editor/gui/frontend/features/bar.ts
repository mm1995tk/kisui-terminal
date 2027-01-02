// 1 行の帯を、入る幅に合わせて減らす。減らす順は internal/core/internal/screen/view の Bar のコメントのとおり。

import { cut, spansWidth, widthOf } from "./cells.ts";
import type { Bar, Span } from "../../schema/wire.ts";

/** 先頭の押せる印の隣に、少なくとも残す桁。残らないなら、その印を出さない。 */
const BUTTON_ROOM = 8;

/** spans の先頭から w 桁。切った後には何も続けない。 */
export function cutSpans(spans: readonly Span[], w: number): Span[] {
  const out: Span[] = [];
  for (const s of spans) {
    const full = widthOf(s.s);
    const text = full > w ? cut(s.s, Math.max(0, w)) : s.s;
    if (text) out.push(text === s.s ? s : { ...s, s: text });
    if (full > w) break;
    w -= full;
  }
  return out;
}

/** 帯 b の、幅 w 桁に出すもの。left と right の間は、地の色で埋める。 */
export function fitBar(b: Bar, w: number): { left: Span[]; right: Span[] } {
  let left = [...(b.left ?? [])];
  let right = [...(b.right ?? [])];
  let shrink = b.shrink;
  if (b.give === "hide" && spansWidth(left) + spansWidth(right) >= w)
    right = [];
  if (b.give === "cut") {
    const name = left[shrink];
    right = cutSpans(
      right,
      w - spansWidth(left) + (name ? widthOf(name.s) : 0),
    );
  }
  const room = Math.max(0, w - spansWidth(right));
  if (left[0]?.do && widthOf(left[0].s) + BUTTON_ROOM > room) {
    left = left.slice(1);
    shrink--;
  }
  if (b.short?.length && spansWidth(left) > room) left = [...b.short];
  const name = shrink >= 0 ? left[shrink] : undefined;
  if (name && spansWidth(left) > room) {
    const others = spansWidth(left) - widthOf(name.s);
    left[shrink] = { ...name, s: cut(name.s, Math.max(0, room - others), "…") };
  }
  return { left: cutSpans([...left, ...(b.tail ?? [])], room), right };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
      expect(
        text(bar({ left: [{ s: "日本" }, { s: "ab" }] }), 3),
      ).toStrictEqual(["日", ""]);
    });
  });
}

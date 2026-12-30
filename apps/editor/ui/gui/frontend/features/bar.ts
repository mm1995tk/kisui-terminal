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

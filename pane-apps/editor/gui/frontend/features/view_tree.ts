// 画面の形（View。分けた場所は、中に 2 つの View を持つ）の中から、要るものを引く。

import type { TextView, View } from "../../schema/wire.ts";
import { never } from "./never.ts";

/** v の中の、文章と木の key。 */
export function keysOf(v: View | null): string[] {
  switch (v?.kind) {
    case "text":
    case "tree":
      return v.key === undefined ? [] : [v.key];
    case "split":
      return [...keysOf(v.first), ...keysOf(v.second)];
    case "list":
    case undefined:
      return [];
    default:
      return never(v);
  }
}

/** v の中の、最初の木の key。 */
export function firstTree(v: View | null): string | undefined {
  if (v?.kind === "split") return firstTree(v.first) ?? firstTree(v.second);
  return v?.kind === "tree" ? v.key : undefined;
}

/** 今いる区画（panes で分けていれば active の側）の形。 */
export function activePane(main: View | null): View | null {
  if (main?.kind !== "split" || main.border !== "panes") return main;
  return main.active === 1 ? main.second : main.first;
}

/** v の中の、今いる文章。差分では、左右のうちカーソルのある側。 */
export function activeText(v: View | null): TextView | undefined {
  if (v?.kind !== "split") return v?.kind === "text" ? v : undefined;
  const [here, other] =
    v.active === 1 ? [v.second, v.first] : [v.first, v.second];
  return activeText(here) ?? activeText(other);
}

/** v の中の、キーを受けている文章（カーソルを描くもの）。 */
export function focusedText(v: View | null): TextView | undefined {
  if (!v) return undefined;
  switch (v.kind) {
    case "text":
      return v.edit?.focused ? v : undefined;
    case "split":
      return focusedText(v.first) ?? focusedText(v.second);
    case "tree":
    case "list":
      return undefined;
    default:
      return never(v);
  }
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  const text = (key: string, focused?: boolean): View => ({
    kind: "text",
    key,
    id: key,
    edit: focused === undefined ? undefined : ({ focused } as TextView["edit"]),
  });
  const split = (border: "diff" | "panes", active: 0 | 1, ...v: [View, View]) =>
    ({ kind: "split", border, first: v[0], second: v[1], active }) as View;

  it("今いる区画。分けていなければ、全体", () => {
    const diff = split("diff", 1, text("old"), text("new"));
    expect(activePane(split("panes", 1, text("a"), diff))).toBe(diff);
    expect(activePane(split("panes", 0, text("a"), diff))).toStrictEqual(
      text("a"),
    );
    expect(activePane(diff)).toBe(diff);
  });

  it("今いる文章。差分では、左右のうちカーソルのある側", () => {
    const diff = (active: 0 | 1) =>
      split("diff", active, text("0.base"), text("0.text"));
    const panes = (active: 0 | 1) =>
      split("panes", active, diff(0), text("1.text"));
    expect(
      [diff(0), diff(1), panes(0), panes(1), text("k"), null].map(
        (v) => activeText(v)?.key,
      ),
    ).toStrictEqual(["0.base", "0.text", "0.base", "1.text", "k", undefined]);
  });

  it("キーを受けている文章", () => {
    const diff = split("diff", 1, text("old", false), text("new", true));
    expect(focusedText(split("panes", 1, text("a", false), diff))?.key).toBe(
      "new",
    );
    expect(focusedText(text("p"))).toBeUndefined();
  });
}

// どの見出しを、Pane の上の端の帯（PaneHead）に、マシンの名前と並べて出すか。帯を何段も重ねず、本文の高さを残すため。

import type { Bar, SplitView, View } from "../../schema/wire.ts";

/** 形 v の見出し。 */
export const headOf = (v: View): Bar | undefined =>
  v.kind === "list" ? undefined : v.head;

/** 2 つに分けている編集の場所。1 つだけなら undefined。 */
export const halvesOf = (v: View): SplitView | undefined =>
  v.kind === "split" && v.border === "panes" ? v : undefined;

/** 見出しの分け方。 */
interface Heads {
  /** 上の端の帯に出すもの */
  top: Bar | undefined;
  /** 帯の下に、画面の幅いっぱいに並べるもの */
  rest: readonly Bar[];
  /** top が、1 つだけの区画の見出しか。そうなら、区画の上には出さない */
  sole: boolean;
}

/**
 * 画面の上の行 bars（差分モードの、比べているものと注意）と、編集の場所 main から、帯に出すものを選ぶ。差分モードなら比べているもの、
 * 区画が 1 つだけなら、その見出し。2 つに分けているときは、どちらのファイル名かが分かるように、それぞれの区画の上に出す。
 */
export function headsOf(bars: readonly Bar[], main: View | null): Heads {
  const [first, ...rest] = bars;
  if (first) return { top: first, rest, sole: false };
  const top = main && !halvesOf(main) ? headOf(main) : undefined;
  return { top, rest: [], sole: top !== undefined };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const bar = (s: string): Bar => ({ left: [{ s }], bg: "tab.bg", shrink: -1 });
  const text = (head: Bar): View => ({
    kind: "text",
    key: head.left![0]!.s,
    id: "a",
    head,
  });

  describe("headsOf", () => {
    const [a, b] = [text(bar("a.go")), text(bar("b.go"))];

    it("区画が 1 つなら、その見出しを帯に出す", () => {
      const got = headsOf([], a);
      expect(got.top?.left?.[0]?.s).toBe("a.go");
      expect(got.sole).toBe(true);
      // 中を 2 つに分けた区画（差分の左右・プレビュー）も、区画としては 1 つ
      const diff = { kind: "split", border: "diff", head: bar("d.go") } as View;
      expect(headsOf([], diff).top?.left?.[0]?.s).toBe("d.go");
    });

    it("左右に分けているときは、帯には出さず、それぞれの区画に任せる", () => {
      const two = {
        kind: "split",
        border: "panes",
        first: a,
        second: b,
      } as View;
      expect(headsOf([], two)).toStrictEqual({
        top: undefined,
        rest: [],
        sole: false,
      });
    });

    it("差分モードでは、比べているものを帯に出し、注意は下に残す", () => {
      const got = headsOf([bar("DIFF"), bar("⚠")], a);
      expect(got.top?.left?.[0]?.s).toBe("DIFF");
      expect(got.rest).toStrictEqual([bar("⚠")]);
      expect(got.sole).toBe(false);
    });

    it("何も開いていなければ、何も出さない", () => {
      expect(headsOf([], null).top).toBeUndefined();
    });
  });
}

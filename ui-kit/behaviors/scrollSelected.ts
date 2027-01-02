import { createEffect } from "solid-js";

/** scrollIntoView を持つもの（テストで本物の要素の代わりに渡せるように、要素の型を狭めてある） */
export type Scrollable = {
  scrollIntoView?: (arg?: ScrollIntoViewOptions) => void;
};

/**
 * 選んだ行を、一番近い、スクロールする入れ物の見える所まで動かす。すでに見えていれば動かさない（block: "nearest"）。
 * 行が無い（まだ描いていない・選ぶ行が無い）ときも、scrollIntoView が無い環境でも、何もしない。
 * 選んだ行の枠が端で切れないようにする余白は、スクロールする入れ物の CSS（scroll-padding。card.css の .card-rows と .card-content）の受け持ち。
 */
export function scrollSelectedIntoView(
  row: Scrollable | null | undefined,
): void {
  row?.scrollIntoView?.({ block: "nearest" });
}

/**
 * 一覧の Dialog で、選んだ行が見える所までスクロールする（選びが替わるたびと、開いたとき）。
 * ブラウザは aria-activedescendant ではスクロールしないので、選びを動かす Dialog は、これで選んだ行を見せる。
 *
 * selected は選びを返す関数（選びの signal を読む。undefined なら、選ぶ行が無いので何もしない）。選びが替わるたびに row を呼ぶ。
 * row は選びから行の要素を引く関数。描き直しのあとに引く（queueMicrotask で 1 つ遅らせる）ので、選びの替わりと同じ回に行が足されても間に合う。
 * 例: `createScrollSelected(index, (i) => list?.children[i])`、`createScrollSelected(selectedOp, (op) => document.getElementById(rowId(op)))`。
 */
export function createScrollSelected<S>(
  selected: () => S | undefined,
  row: (selected: S) => Scrollable | null | undefined,
): void {
  createEffect(() => {
    const s = selected();
    if (s === undefined) return;
    queueMicrotask(() => scrollSelectedIntoView(row(s)));
  });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("scrollSelectedIntoView", () => {
    it("行を block: nearest で見える所へ動かす", () => {
      const calls: unknown[] = [];
      scrollSelectedIntoView({ scrollIntoView: (a) => calls.push(a) });
      expect(calls).toStrictEqual([{ block: "nearest" }]);
    });

    it("行が無くても、scrollIntoView が無くても、何もしない", () => {
      scrollSelectedIntoView(undefined);
      scrollSelectedIntoView(null);
      scrollSelectedIntoView({});
    });
  });
}

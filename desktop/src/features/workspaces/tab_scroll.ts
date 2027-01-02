// サイドバーのタブの段を、どのタブが見えるところまでスクロールするか。スクロールするのは、タブの段の画面（BandItem.tsx）。

/** タブの段が、見せるかどうかを決めるときの、ある時点のタブ（#284）。 */
export interface TabsSnapshot {
  gws: string;
  keys: string[];
  shown: string;
}

/**
 * タブの段で、見える所までスクロールするタブのキー（無ければ undefined）。
 * - 初めて描いたとき・別のワークスペースに移ったとき・タブが空から一度に埋まったとき（起動直後に後から届く）：出しているタブ
 * - 出しているタブが替わったとき：出しているタブ（足したタブが出ることが多いので、足したタブより先）
 * - 出しているタブは同じで、タブが増えたとき：増えたうちの最後のタブ
 * - 減った・並べ替えただけのとき：スクロールしない
 */
export function tabToReveal(
  prev: TabsSnapshot | undefined,
  now: TabsSnapshot,
): string | undefined {
  const shown = now.keys.includes(now.shown) ? now.shown : undefined;
  if (!prev || prev.gws !== now.gws || prev.keys.length === 0) return shown;
  if (prev.shown !== now.shown) return shown;
  const added = now.keys.filter((k) => !prev.keys.includes(k));
  return added[added.length - 1];
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  /** `<ワークスペース> <タブの並び> <出しているタブ>` */
  const snap = (s: string): TabsSnapshot => {
    const [gws, keys, shown] = s.split(" ");
    return { gws, keys: [...keys.replace("-", "")], shown };
  };

  it.each<[string, string | undefined, string, string | undefined]>([
    ["初めて描いた", undefined, "a xy y", "y"],
    ["別のワークスペースに移った", "a x x", "b pq q", "q"],
    ["空から一度に埋まった", "a - -", "a xyz x", "x"],
    ["出しているタブが替わった", "a xy x", "a xy y", "y"],
    ["足したタブより、出しているタブが先", "a xy x", "a xyzw z", "z"],
    [
      "出しているタブは同じで増えたら、最後に増えたもの",
      "a x x",
      "a xyz x",
      "z",
    ],
    ["減った", "a xy x", "a x x", undefined],
    ["並べ替えた", "a xy x", "a yx x", undefined],
    ["出しているタブが並びに無い", undefined, "a xy z", undefined],
  ])("%s（#284）", (_, was, now, want) => {
    expect(tabToReveal(was === undefined ? was : snap(was), snap(now))).toBe(
      want,
    );
  });
}

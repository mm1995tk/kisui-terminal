// 分けた場所の境目の位置（前の部分の割合）と、その記録。

import type { KeyValueStore } from "#desktop/features/key_value_store.ts";
import type { Border } from "../../schema/wire.ts";

/** 境目を動かしていないときの、前の部分の割合。サイドバーは、CSS で幅の上限と下限を決める。 */
export const DEFAULT_SHARE: Readonly<Record<Border, number>> = {
  side: 0.2,
  tree: 0.7,
  panes: 0.5,
  preview: 0.5,
  diff: 0.5,
  search: 0.5,
};

/** 境目ごとの割合。動かしていないものは無い。 */
export type Shares = Partial<Record<Border, number>>;

/** 動かした境目の位置を記録する名前。 */
const SHARES_KEY = "editor.borders";

/** 記録してある境目の位置。読めなければ、動かしていないものとする。 */
export function loadShares(store: KeyValueStore | undefined): Shares {
  try {
    const v: unknown = JSON.parse(store?.getItem(SHARES_KEY) ?? "{}");
    return Object.fromEntries(
      Object.entries(v ?? {}).filter(
        ([k, n]) =>
          k in DEFAULT_SHARE && typeof n === "number" && n > 0 && n < 1,
      ),
    );
  } catch {
    return {};
  }
}

/** 境目の位置を記録する。 */
export function saveShares(
  store: KeyValueStore | undefined,
  shares: Shares,
): void {
  store?.setItem(SHARES_KEY, JSON.stringify(shares));
}

const entries = (s: Shares) => Object.entries(s) as [Border, number][];

/** 境目を to へ動かした後の位置。割合が 0 のものは、動かす前の所に戻す。 */
export function moveShares(was: Shares, to: Shares): Shares {
  const next = { ...was };
  for (const [b, share] of entries(to))
    if (share > 0) next[b] = share;
    else delete next[b];
  return next;
}

/** shj が頼んだ位置 asked のうち、動かすもの。shj は全部の境目を送る。知らせた割合 told と同じものは、動かしていない。 */
export function askedShares(asked: Shares, told: Shares): Shares {
  return Object.fromEntries(
    entries(asked).filter(
      ([b, n]) => n === 0 || Math.abs(n - (told[b] ?? 0)) > 1e-4,
    ),
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function memory(saved?: string) {
    const m = new Map<string, string>();
    const store = {
      getItem: () => saved ?? m.get("editor.borders") ?? null,
      setItem: (k: string, v: string) => void m.set(k, v),
    };
    return store;
  }

  describe("境目の位置", () => {
    it("記録したものを読み戻す", () => {
      const store = memory();
      expect(loadShares(store)).toStrictEqual({});
      saveShares(store, { side: 0.3, diff: 0.6 });
      expect(loadShares(store)).toStrictEqual({ side: 0.3, diff: 0.6 });
    });

    it("読めない記録と、無い境目・使えない割合は、動かしていないものとする", () => {
      expect(loadShares(undefined)).toStrictEqual({});
      expect(loadShares(memory("{"))).toStrictEqual({});
      expect(loadShares(memory("null"))).toStrictEqual({});
      expect(
        loadShares(
          memory('{"side":0.3,"tree":0,"panes":1,"preview":"0.5","other":0.5}'),
        ),
      ).toStrictEqual({ side: 0.3 });
    });

    it("動かしたものだけを変え、割合が 0 のものは、動かす前の所に戻す", () => {
      const was: Shares = { side: 0.3, diff: 0.6 };
      expect(moveShares(was, { diff: 0, tree: 0.4 })).toStrictEqual({
        side: 0.3,
        tree: 0.4,
      });
      expect(was).toStrictEqual({ side: 0.3, diff: 0.6 });
    });

    it("shj が送り返しただけの位置は、動かしたことにしない", () => {
      expect(
        askedShares(
          { side: 0.20001, tree: 0.75, panes: 0 },
          { side: 0.2, tree: 0.7, panes: 0.5 },
        ),
      ).toStrictEqual({ tree: 0.75, panes: 0 });
    });
  });
}

// サイドバーとターミナルの境目の大きさ（#526）。マウスのドラッグとリサイズモード（Cmd+R / Ctrl+Shift+R）が動かす境目の値と、その決まり。
// DOM には触らない（テストできるように）。キーは TUI の pane-apps/editor/tui/resize.go と同じ。
//
// - sidebar：サイドバーとその右の境目（サイドバーの幅 px）。値は覚えておき、GUI を起動し直しても残す。
// - tabs：サイドバーの中の、タブの段とその下の境目（#284）。決めるのはタブの段の高さ（サイドバーの高さに対する %）で、下へ動かすと高くなる。値は覚えておく。決めていなければ、元の大きさを上限に中身の高さまで縮む（#634）。元の大きさは設定の [gui.sidebar] tabs-height（無ければ 40）。
// - 右の欄の中の、欄どうしの Pane border（#18）：割合は、Main Window の持つ分割の木にある（app/desktop/src/features/serve_panes/layouts.ts）。ここは動かすキーだけを決める。
// キー：Tab / Shift+Tab で動かす Pane border を替え、←→（h l）か↑↓（k j）で動かす。縦の Pane border は左右、横の Pane border は上下だけ効く。

import type { KeyValueStore } from "../../features/key_value_store.ts";

/** 動かせる境目。サイドバーの右（sidebar）と、サイドバーの中の、タブの段とその下の境目（tabs）。 */
export type Border = "sidebar" | "tabs";

/** Pane border の、決めた値。無いものは元の大きさ。 */
export type PaneSizes = Partial<Record<Border, number>>;

/** 元の大きさ。 */
export const DEFAULT_SIZES: Readonly<Record<Border, number>> = {
  sidebar: 300,
  tabs: 40, // サイドバーの高さの %（設定の [gui.sidebar] tabs-height で変えられる）
};

/**
 * 境目ごとの下限と上限。サイドバーの幅の上限は固定の値を持たず（無限）、
 * Window の大きさで決まる上限（sidebarMax）だけが効く（#501）。
 */
export const LIMITS: Readonly<Record<Border, readonly [number, number]>> = {
  sidebar: [200, Number.POSITIVE_INFINITY],
  tabs: [10, 90], // %。native/src/config.rs の TABS_HEIGHT_RANGE と同じ
};

/** キーを 1 回押したときに Pane border が動く量（px）。 */
export const KEY_STEP: Readonly<Record<Border, number>> = {
  sidebar: 20,
  tabs: 5, // %
};

const STORAGE_KEY = "shijimi.paneSizes";

/**
 * v を Pane border b の範囲に収め、整数に丸める。max は今の画面で効く上限（Dialog の大きさで決まる。LIMITS より小さいときだけ効く）。
 */
function clampBorder(b: Border, v: number, max?: number): number {
  const [lo, hi] = LIMITS[b];
  const top = Math.max(lo, Math.min(hi, max ?? hi));
  return Math.min(top, Math.max(lo, Math.round(v)));
}

/** 覚えておいた大きさを読む。壊れていたり範囲外のものは捨てる（前の版が覚えた、今は無い境目の値も捨てる）。 */
export function loadSizes(store: KeyValueStore | undefined): PaneSizes {
  let raw: unknown;
  try {
    const s = store?.getItem(STORAGE_KEY);
    raw = s ? JSON.parse(s) : null;
  } catch {
    return {};
  }
  const out: PaneSizes = {};
  if (typeof raw !== "object" || raw === null) return out;
  for (const b of Object.keys(LIMITS) as Border[]) {
    const v = (raw as Record<string, unknown>)[b];
    if (typeof v !== "number" || !Number.isFinite(v)) continue;
    const [lo, hi] = LIMITS[b];
    if (v >= lo && v <= hi) out[b] = v;
  }
  return out;
}

/** 大きさを覚えておく。書けなくても例外にしない。 */
export function saveSizes(
  store: KeyValueStore | undefined,
  sizes: PaneSizes,
): void {
  try {
    store?.setItem(STORAGE_KEY, JSON.stringify(sizes));
  } catch {
    // 覚えられなくても、今の画面は変わらない
  }
}

/** Pane border b の今の値（決めていなければ fallback、それも無ければ元の大きさ。fallback は設定ファイルで決めた元の大きさ）。 */
export function sizeOf(sizes: PaneSizes, b: Border, fallback?: number): number {
  return sizes[b] ?? fallback ?? DEFAULT_SIZES[b];
}

/** sizes の b を v にしたもの（範囲に収める）。 */
export function withSize(
  sizes: PaneSizes,
  b: Border,
  v: number,
  max?: number,
): PaneSizes {
  return { ...sizes, [b]: clampBorder(b, v, max) };
}

/** Pane border b を元の大きさに戻したもの。 */
export function withoutSize(sizes: PaneSizes, b?: Border): PaneSizes {
  if (!b) return {};
  const { [b]: _, ...rest } = sizes;
  return rest;
}

/**
 * sizes の動きを当てる。max は今の画面で効く上限。
 * 値が上限を超えていたら（Dialog を狭めたあとなど）上限から動かす（見えない分を動かして反応が無くならないように）。
 */
export function applyMove(
  sizes: PaneSizes,
  border: Border,
  step: number,
  max?: number,
): PaneSizes {
  let cur = sizeOf(sizes, border);
  if (max !== undefined) cur = Math.min(cur, max);
  return withSize(sizes, border, cur + step, max);
}

const SIDEBAR_OPEN_KEY = "kisui.sidebarOpen";

/** サイドバーが開いているか（リーダーの b で開け閉めする）。覚えていなければ・壊れていれば開いている。 */
export function loadSidebarOpen(store: KeyValueStore | undefined): boolean {
  try {
    return store?.getItem(SIDEBAR_OPEN_KEY) !== "0";
  } catch {
    return true;
  }
}

/** サイドバーの開け閉めを覚えておく。書けなくても例外にしない。 */
export function saveSidebarOpen(
  store: KeyValueStore | undefined,
  open: boolean,
): void {
  try {
    store?.setItem(SIDEBAR_OPEN_KEY, open ? "1" : "0");
  } catch {
    // 覚えられなくても、今の画面は変わらない
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { memoryStore } =
    await import("../../../tests/support/memory_store.ts");

  /** 前に saved を覚えた記録 */
  const savedSizes = (saved: unknown) =>
    memoryStore({
      [STORAGE_KEY]: typeof saved === "string" ? saved : JSON.stringify(saved),
    });
  /** 何をしても失敗する記録 */
  const broken: KeyValueStore = {
    getItem: () => {
      throw new Error("blocked");
    },
    setItem: () => {
      throw new Error("blocked");
    },
  };

  describe("境目の大きさ", () => {
    it("範囲に収めて整数にし、戻すと元の大きさになる。タブの段の元の大きさは、設定の値が先", () => {
      expect(sizeOf({}, "sidebar")).toBe(300);
      expect(withSize({}, "sidebar", 250.4)).toStrictEqual({ sidebar: 250 });
      expect(withSize({}, "sidebar", 10)).toStrictEqual({ sidebar: 200 });
      // サイドバーの上限は、Window の幅で決まる値だけ
      expect(withSize({}, "sidebar", 9999)).toStrictEqual({ sidebar: 9999 });
      expect(withSize({}, "sidebar", 9999, 700)).toStrictEqual({
        sidebar: 700,
      });
      expect(withSize({}, "tabs", 3)).toStrictEqual({ tabs: 10 });
      expect(withSize({}, "tabs", 99)).toStrictEqual({ tabs: 90 });

      expect([sizeOf({}, "tabs"), sizeOf({}, "tabs", 25)]).toStrictEqual([
        40, 25,
      ]);
      expect(sizeOf({ tabs: 60 }, "tabs", 25)).toBe(60);
      const both = { sidebar: 280, tabs: 70 };
      expect(withoutSize(both, "tabs")).toStrictEqual({ sidebar: 280 });
      expect(withoutSize(both)).toStrictEqual({});
    });

    it("動かしても端を超えて溜めない。上限を超えて覚えていても、上限から動き出す", () => {
      expect(applyMove({}, "sidebar", 20)).toStrictEqual({ sidebar: 320 });
      expect(applyMove({ sidebar: 205 }, "sidebar", -20).sidebar).toBe(200);
      expect(applyMove({ sidebar: 340 }, "sidebar", 20, 350).sidebar).toBe(350);
      expect(applyMove({ sidebar: 600 }, "sidebar", -20, 350).sidebar).toBe(
        330,
      );
      expect(applyMove({ tabs: 88 }, "tabs", 5)).toStrictEqual({ tabs: 90 });
    });

    it("覚えて読み戻す。壊れた値・範囲外の値・今は無い境目の値は捨てる", () => {
      const s = memoryStore();
      // 大きな Window で広げた幅も、捨てない
      const sizes = { sidebar: 1200, tabs: 55 };
      saveSizes(s, sizes);
      expect(loadSizes(s)).toStrictEqual(sizes);
      expect(loadSizes(savedSizes("not json"))).toStrictEqual({});
      expect(loadSizes(savedSizes({ sidebar: 10, tabs: 95 }))).toStrictEqual(
        {},
      );
      expect(
        loadSizes(savedSizes({ sidebar: 400, term: 200, diff: 30 })),
      ).toStrictEqual({ sidebar: 400 });
    });
  });

  it("サイドバーの開け閉めを覚えて読み戻す。覚えていなければ開いている", () => {
    const s = memoryStore();
    expect(loadSidebarOpen(s)).toBe(true);
    for (const open of [false, true]) {
      saveSidebarOpen(s, open);
      expect(loadSidebarOpen(s)).toBe(open);
    }
    expect(loadSidebarOpen(memoryStore({ [SIDEBAR_OPEN_KEY]: "x" }))).toBe(
      true,
    );
  });

  it("読めない・書けない記録でも、元の値で動く", () => {
    expect(loadSizes(broken)).toStrictEqual({});
    expect(loadSidebarOpen(broken)).toBe(true);
    saveSizes(broken, {});
    saveSidebarOpen(broken, false);
  });
}

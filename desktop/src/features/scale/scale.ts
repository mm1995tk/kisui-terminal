// 画面全体の大きさ（#594）。キーは commands.ts の表：Shortcut は Mac が Cmd = / Cmd - / Cmd 0、Linux が Ctrl = / Ctrl 0、リーダーは v + - 0。
// Tauri の webview の zoom で変える。CSS の px はそのままで Window の幅が狭く（広く）見えるので、
// サイドバー・ツリー・ターミナルが同じ割合で変わり、ターミナルは欄の大きさの変化（ResizeObserver）で合わせ直す。
// DOM にも Tauri にも触らない（テストできるように）。

import type { KeyValueStore } from "../keyValueStore.ts";

/** Window の中の画面全体の大きさを変える（1 が元の大きさ）。本物は infrastructure/tauri/scale.ts。 */
export type ApplyScale = (v: number) => Promise<void>;

/** 選べる大きさ。1 が元の大きさ。 */
export const SCALES: readonly number[] = [
  0.7, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2,
];

/** 初めて開いたときの大きさ。Cmd 0 で戻る先。覚えた大きさが無い・壊れているときもこれ。 */
export const DEFAULT_SCALE = 1;

/** 大きさを変える動き。 */
export type ScaleAction = "in" | "out" | "reset";

const STORAGE_KEY = "shijimi.uiScale";

/** 選べる大きさのうち、v に一番近いもの。 */
function nearest(v: number): number {
  return SCALES.reduce((a, b) => (Math.abs(b - v) < Math.abs(a - v) ? b : a));
}

/** 今の大きさ cur に動きを当てた、次の大きさ。端ではそのまま。 */
export function nextScale(cur: number, a: ScaleAction): number {
  if (a === "reset") return DEFAULT_SCALE;
  const i = SCALES.indexOf(nearest(cur));
  const j = Math.min(SCALES.length - 1, Math.max(0, i + (a === "in" ? 1 : -1)));
  return SCALES[j];
}

/** 覚えておいた大きさを読む。無い・壊れている・選べない値は初期値。 */
export function loadScale(store: KeyValueStore | undefined): number {
  try {
    const v = Number(store?.getItem(STORAGE_KEY));
    return SCALES.includes(v) ? v : DEFAULT_SCALE;
  } catch {
    return DEFAULT_SCALE;
  }
}

/** 大きさを覚えておく。書けなくても例外にしない。 */
export function saveScale(store: KeyValueStore | undefined, v: number): void {
  try {
    store?.setItem(STORAGE_KEY, String(v));
  } catch {
    // 覚えられなくても、今の画面は変わらない
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("表示の大きさ（#594）", () => {
    it("大きさは選べる値の隣へ動き、端で止まり、0 で戻る", () => {
      expect(nextScale(1, "in")).toBe(1.1);
      expect(nextScale(1, "out")).toBe(0.9);
      expect(nextScale(2, "in")).toBe(2);
      expect(nextScale(0.7, "out")).toBe(0.7);
      expect(nextScale(1.5, "reset")).toBe(1);
    });
    it("覚えた大きさを読み、壊れた値は元に戻す", () => {
      const mem = (v: string | null) => ({
        getItem: () => v,
        setItem: () => {},
      });
      expect(loadScale(mem("1.25"))).toBe(1.25);
      expect(loadScale(mem("9"))).toBe(1);
      expect(loadScale(mem("x"))).toBe(1);
      expect(loadScale(mem(null))).toBe(1);
      expect(loadScale(undefined)).toBe(1);
      let saved = "";
      saveScale({ getItem: () => null, setItem: (_k, v) => (saved = v) }, 1.5);
      expect(saved).toBe("1.5");
    });
  });
}

// 画像のペインの拡大・縮小と、見える場所の移動（#93）。docs/key-design.md の 5 章の「画像のペイン」のキー。
// DOM には触らない。表示は、ペインに収めた大きさ（倍率 1）に、倍率と平行移動を CSS の transform で重ねる。
//
// 場所のキーなので、リーダーの木（commands.ts）には載せない。`?` の一覧に出す行は place_keys.ts の表にあり、
// 受ける判定（imageKey）と合っているかは、表の側のテストが確かめる。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";

/** 倍率の下限と上限（ペインに収めた大きさを 1 とする）。 */
const MIN_SCALE = 0.25;
const MAX_SCALE = 16;
/** キーで 1 回押すと変わる倍率（1.25 倍）。 */
export const KEY_STEP = 1.25;
/** 矢印・h j k l で 1 回に動かす幅（見える範囲に対する割合）。 */
const PAN_STEP = 0.1;

export type Dir = "left" | "right" | "up" | "down";

/** 画像のペインのキーの働き。pan は、見える場所を動かす向き。 */
export type ImageKey =
  | { kind: "zoom"; dir: "in" | "out" }
  | { kind: "reset" }
  | { kind: "pan"; dir: Dir }
  | { kind: "leave" }
  | { kind: "help" };

const ARROWS: Record<string, Dir> = {
  ArrowLeft: "left",
  ArrowRight: "right",
  ArrowUp: "up",
  ArrowDown: "down",
};
const VIM: Record<string, Dir> = {
  h: "left",
  l: "right",
  k: "up",
  j: "down",
};

/**
 * 画像のペインにフォーカスがあるときのキー e の働き。当てはまらなければ null（GUI のキーや、ブラウザの動きに回す）。
 * Ctrl・Alt・Meta を押していれば null。全体の倍率の Cmd+=・Ctrl+= などは、ここまで来ずに GUI が先に受ける。
 */
export function imageKey(e: KeyLike): ImageKey | null {
  if (e.ctrlKey || e.altKey || e.metaKey || isComposingKey(e)) return null;
  switch (e.key) {
    case "+":
    case "=":
      return { kind: "zoom", dir: "in" };
    case "-":
      return { kind: "zoom", dir: "out" };
    case "0":
      return e.shiftKey ? null : { kind: "reset" };
    case "Escape":
      return e.shiftKey ? null : { kind: "leave" };
    case "?":
      return { kind: "help" };
  }
  const arrow = ARROWS[e.key];
  if (arrow) return e.shiftKey ? null : { kind: "pan", dir: arrow };
  const vim = VIM[e.key];
  return vim ? { kind: "pan", dir: vim } : null;
}

export interface Size {
  w: number;
  h: number;
}

/** 見える場所の動き。x・y は、画像の中心がペインの中心から離れた幅（px）。 */
export interface View {
  scale: number;
  x: number;
  y: number;
}

export const HOME: View = { scale: 1, x: 0, y: 0 };

function clamp(v: number, lo: number, hi: number): number {
  return Math.min(Math.max(v, lo), hi);
}

/** 倍率を範囲に収める。1 に近いときは 1 にそろえる（拡大して縮小したとき、ずれが残らないように）。 */
function clampScale(s: number): number {
  const c = clamp(s, MIN_SCALE, MAX_SCALE);
  return Math.abs(c - 1) < 1e-6 ? 1 : c;
}

/**
 * 画像がペインからはみ出す分だけ動かせる。はみ出さない向きは中央に置く。
 * base はペインに収めたときの画像の大きさ、view はペインの本文の大きさ。
 */
export function clampView(v: View, base: Size, view: Size): View {
  const scale = clampScale(v.scale);
  const lim = (img: number, box: number) =>
    Math.max(0, (img * scale - box) / 2);
  const mx = lim(base.w, view.w);
  const my = lim(base.h, view.h);
  // + 0 は -0 を 0 にする
  return { scale, x: clamp(v.x, -mx, mx) + 0, y: clamp(v.y, -my, my) + 0 };
}

/**
 * 倍率を factor 倍にする。at は、動かさない点（ペインの中心からの px。マウスの位置。キーなら中心 {0,0}）。
 */
export function zoomBy(
  v: View,
  factor: number,
  at: { x: number; y: number },
  base: Size,
  view: Size,
): View {
  const scale = clampScale(v.scale * factor);
  const r = scale / v.scale;
  return clampView(
    { scale, x: at.x - r * (at.x - v.x), y: at.y - r * (at.y - v.y) },
    base,
    view,
  );
}

/** 見える場所を dir へ 1 歩動かす（画像は逆向きに動く）。 */
export function panBy(v: View, dir: Dir, base: Size, view: Size): View {
  const dx = dir === "left" ? -1 : dir === "right" ? 1 : 0;
  const dy = dir === "up" ? -1 : dir === "down" ? 1 : 0;
  return clampView(
    {
      scale: v.scale,
      x: v.x - dx * view.w * PAN_STEP,
      y: v.y - dy * view.h * PAN_STEP,
    },
    base,
    view,
  );
}

/** ドラッグで dx・dy（px）だけ画像を動かす。 */
export function dragBy(
  v: View,
  dx: number,
  dy: number,
  base: Size,
  view: Size,
): View {
  return clampView({ scale: v.scale, x: v.x + dx, y: v.y + dy }, base, view);
}

/** Ctrl+ホイール（ピンチもこの形で届く）の deltaY から、倍率の掛け目。上へ回す（deltaY < 0）と拡大。 */
export function wheelFactor(deltaY: number, deltaMode = 0): number {
  const px =
    deltaMode === 1 ? deltaY * 16 : deltaMode === 2 ? deltaY * 400 : deltaY;
  return Math.exp(-clamp(px, -200, 200) * 0.01);
}

/** 画像に当てる CSS の transform。 */
export function transformOf(v: View): string {
  return `translate(${v.x}px, ${v.y}px) scale(${v.scale})`;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const key = (key: string, extra: object = {}) => ({
    key,
    ctrlKey: false,
    altKey: false,
    metaKey: false,
    shiftKey: false,
    ...extra,
  });

  describe("imageKey", () => {
    it.each<[string, ImageKey | null]>([
      ["+", { kind: "zoom", dir: "in" }],
      ["=", { kind: "zoom", dir: "in" }],
      ["-", { kind: "zoom", dir: "out" }],
      ["0", { kind: "reset" }],
      ["h", { kind: "pan", dir: "left" }],
      ["j", { kind: "pan", dir: "down" }],
      ["k", { kind: "pan", dir: "up" }],
      ["l", { kind: "pan", dir: "right" }],
      ["ArrowLeft", { kind: "pan", dir: "left" }],
      ["ArrowDown", { kind: "pan", dir: "down" }],
      ["ArrowUp", { kind: "pan", dir: "up" }],
      ["ArrowRight", { kind: "pan", dir: "right" }],
      ["Escape", { kind: "leave" }],
      ["?", { kind: "help" }],
      ["a", null],
      ["H", null],
    ])("%s は %j", (k, want) => {
      expect(imageKey(key(k))).toStrictEqual(want);
    });

    it("全体の倍率のキー（Cmd+=・Ctrl+=・Cmd+0）や修飾キー付き・変換中は受けない", () => {
      for (const over of ["ctrlKey", "metaKey", "altKey", "isComposing"])
        for (const k of ["=", "-", "0", "h"])
          expect(imageKey(key(k, { [over]: true })), `${over} ${k}`).toBeNull();
    });

    it("Shift を重ねても、+ と ? は受け、矢印と 0 は受けない", () => {
      const shift = (k: string) => imageKey(key(k, { shiftKey: true }));
      expect(shift("+")).toStrictEqual({ kind: "zoom", dir: "in" });
      expect(shift("?")).toStrictEqual({ kind: "help" });
      expect(shift("ArrowLeft")).toBeNull();
      expect(shift("0")).toBeNull();
    });
  });

  // 400×300 の画像を、800×600 のペインで見る
  const base = { w: 400, h: 300 };
  const view = { w: 800, h: 600 };
  const center = { x: 0, y: 0 };
  const zoom = (v: View, factor: number, at = center) =>
    zoomBy(v, factor, at, base, view);

  describe("zoomBy", () => {
    it("段階で拡大して同じだけ縮小すると、元に戻る", () => {
      const steps = [1, 1, 1, -1, -1, -1].map((n) => KEY_STEP ** n);
      expect(steps.reduce((v, f) => zoom(v, f), HOME)).toStrictEqual(HOME);
    });

    it("上限と下限で止まる", () => {
      expect(zoom(HOME, 1000).scale).toBe(MAX_SCALE);
      expect(zoom(HOME, 0.0001).scale).toBe(MIN_SCALE);
    });

    it("マウスの下の点は動かない（画像の中心からの距離が、倍率の分だけ伸びる）", () => {
      const at = { x: 100, y: 50 };
      const v = zoomBy(HOME, 4, at, view, view);
      expect([v.scale, at.x - v.x, at.y - v.y]).toStrictEqual([4, 400, 200]);
    });

    it("縮小して収まると、位置は中央に戻る", () => {
      expect(zoom({ scale: 4, x: 300, y: 200 }, 1 / 8)).toStrictEqual({
        scale: 0.5,
        x: 0,
        y: 0,
      });
    });
  });

  describe("clampView・panBy・dragBy", () => {
    it("収まっているうちは中央のまま（動かせない）", () => {
      expect(panBy(HOME, "right", base, view)).toStrictEqual(HOME);
      expect(dragBy(HOME, 50, 50, base, view)).toStrictEqual(HOME);
    });

    it("拡大するとはみ出した分だけ動かせる", () => {
      const z = { scale: 4, x: 0, y: 0 }; // 1600×1200
      // 見える場所が左・下へ（画像は逆へ）、ペインの 1 割
      expect(panBy(z, "left", base, view)).toStrictEqual({ ...z, x: 80 });
      expect(panBy(z, "down", base, view)).toStrictEqual({ ...z, y: -60 });
      const edge = { scale: 4, x: 400, y: -300 };
      expect(dragBy(z, 5000, -5000, base, view)).toStrictEqual(edge);
      expect(
        clampView({ scale: 4, x: 9999, y: -9999 }, base, view),
      ).toStrictEqual(edge);
    });
  });

  it("wheelFactor：上へ回すと拡大、下へ回すと縮小。大きな値は頭打ち", () => {
    expect(wheelFactor(-10)).toBeGreaterThan(1);
    expect(wheelFactor(10)).toBeLessThan(1);
    expect(wheelFactor(-100000)).toBe(wheelFactor(-200));
    // 行の単位（deltaMode 1）は、px より大きく効く
    expect(wheelFactor(-1, 1)).toBeGreaterThan(wheelFactor(-1, 0));
  });

  it("transformOf は、CSS の transform の文字列", () => {
    expect(transformOf({ scale: 2, x: 3, y: -4 })).toBe(
      "translate(3px, -4px) scale(2)",
    );
  });
}

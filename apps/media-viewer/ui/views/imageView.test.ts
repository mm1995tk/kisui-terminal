import { describe, expect, it } from "vitest";

import {
  clampView,
  dragBy,
  HOME,
  imageKey,
  MAX_SCALE,
  MIN_SCALE,
  KEY_STEP,
  panBy,
  transformOf,
  wheelFactor,
  zoomBy,
} from "./imageView.ts";

const key = (key: string, extra: object = {}) => ({
  key,
  ctrlKey: false,
  altKey: false,
  metaKey: false,
  shiftKey: false,
  ...extra,
});

describe("imageKey", () => {
  it("+ = で拡大、- で縮小、0 で元に戻す", () => {
    expect(imageKey(key("+", { shiftKey: true }))).toStrictEqual({
      kind: "zoom",
      dir: "in",
    });
    expect(imageKey(key("="))).toStrictEqual({ kind: "zoom", dir: "in" });
    expect(imageKey(key("-"))).toStrictEqual({ kind: "zoom", dir: "out" });
    expect(imageKey(key("0"))).toStrictEqual({ kind: "reset" });
  });

  it("矢印と h j k l で動かす", () => {
    expect(imageKey(key("h"))).toStrictEqual({ kind: "pan", dir: "left" });
    expect(imageKey(key("j"))).toStrictEqual({ kind: "pan", dir: "down" });
    expect(imageKey(key("k"))).toStrictEqual({ kind: "pan", dir: "up" });
    expect(imageKey(key("l"))).toStrictEqual({ kind: "pan", dir: "right" });
    expect(imageKey(key("ArrowLeft"))).toStrictEqual({
      kind: "pan",
      dir: "left",
    });
    expect(imageKey(key("ArrowDown"))).toStrictEqual({
      kind: "pan",
      dir: "down",
    });
  });

  it("Esc で戻る、? で一覧", () => {
    expect(imageKey(key("Escape"))).toStrictEqual({ kind: "leave" });
    expect(imageKey(key("?", { shiftKey: true }))).toStrictEqual({
      kind: "help",
    });
  });

  it("全体の倍率のキー（Cmd+=・Ctrl+=・Cmd+0）や修飾キー付きは受けない", () => {
    for (const mod of ["ctrlKey", "metaKey", "altKey"]) {
      expect(imageKey(key("=", { [mod]: true }))).toBeNull();
      expect(imageKey(key("-", { [mod]: true }))).toBeNull();
      expect(imageKey(key("0", { [mod]: true }))).toBeNull();
      expect(imageKey(key("h", { [mod]: true }))).toBeNull();
    }
  });

  it("Shift+矢印・Shift+0・かな漢字変換中・ほかの字は受けない", () => {
    expect(imageKey(key("ArrowLeft", { shiftKey: true }))).toBeNull();
    expect(imageKey(key("0", { shiftKey: true }))).toBeNull();
    expect(imageKey(key("h", { isComposing: true }))).toBeNull();
    expect(imageKey(key("a"))).toBeNull();
    expect(imageKey(key("H"))).toBeNull();
  });
});

const base = { w: 400, h: 300 };
const view = { w: 800, h: 600 };

describe("zoomBy", () => {
  it("段階で拡大して同じだけ縮小すると、元に戻る", () => {
    let v = HOME;
    for (let i = 0; i < 3; i++)
      v = zoomBy(v, KEY_STEP, { x: 0, y: 0 }, base, view);
    for (let i = 0; i < 3; i++)
      v = zoomBy(v, 1 / KEY_STEP, { x: 0, y: 0 }, base, view);
    expect(v).toStrictEqual(HOME);
  });

  it("上限と下限で止まる", () => {
    const big = zoomBy(HOME, 1000, { x: 0, y: 0 }, base, view);
    expect(big.scale).toBe(MAX_SCALE);
    const small = zoomBy(HOME, 0.0001, { x: 0, y: 0 }, base, view);
    expect(small.scale).toBe(MIN_SCALE);
  });

  it("マウスの下の点は動かない", () => {
    const at = { x: 100, y: 50 };
    const v = zoomBy(HOME, 4, at, { w: 800, h: 600 }, { w: 800, h: 600 });
    // 画像の中心からの距離 q が、倍率で s 倍になる位置にあった点が、同じ場所に残る
    expect(v.scale).toBe(4);
    expect(at.x - v.x).toBe(4 * (at.x - 0));
    expect(at.y - v.y).toBe(4 * (at.y - 0));
  });
});

describe("clampView / panBy / dragBy", () => {
  it("収まっているうちは中央のまま（動かせない）", () => {
    expect(panBy(HOME, "right", base, view)).toStrictEqual(HOME);
    expect(dragBy(HOME, 50, 50, base, view)).toStrictEqual(HOME);
  });

  it("拡大するとはみ出した分だけ動かせる", () => {
    const z = { scale: 4, x: 0, y: 0 }; // 1600x1200 の画像を 800x600 で見る
    const r = panBy(z, "left", base, view);
    expect(r.x).toBe(80); // 見える場所が左へ（画像は右へ）
    const far = dragBy(z, 5000, -5000, base, view);
    expect(far).toStrictEqual({ scale: 4, x: 400, y: -300 });
    expect(
      clampView({ scale: 4, x: -9999, y: 9999 }, base, view),
    ).toStrictEqual({
      scale: 4,
      x: -400,
      y: 300,
    });
  });

  it("縮小して収まると、位置は中央に戻る", () => {
    const v = zoomBy(
      { scale: 4, x: 300, y: 200 },
      1 / 8,
      { x: 0, y: 0 },
      base,
      view,
    );
    expect(v.scale).toBe(0.5);
    expect(v.x).toBe(0);
    expect(v.y).toBe(0);
  });
});

describe("wheelFactor / transformOf", () => {
  it("上へ回すと拡大、下へ回すと縮小。大きな値は頭打ち", () => {
    expect(wheelFactor(-10) > 1).toBeTruthy();
    expect(wheelFactor(10) < 1).toBeTruthy();
    expect(wheelFactor(-100000)).toBe(wheelFactor(-200));
    expect(wheelFactor(-1, 1) > wheelFactor(-1, 0)).toBeTruthy();
  });

  it("transform の文字列", () => {
    expect(transformOf({ scale: 2, x: 3, y: -4 })).toBe(
      "translate(3px, -4px) scale(2)",
    );
  });
});

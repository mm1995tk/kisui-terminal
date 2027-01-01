// 浮かせた Pane（Floating Pane）の場所の計算。並びの大きさに対する割合（0〜1）で持つ。DOM を使わない。
import type { PaneFloat } from "./app.ts";
import {
  firstPane,
  layoutPanes,
  type Direction,
  type PaneLayout,
  type Rect,
} from "./tree.ts";

/** 浮かせた Pane の、いちばん小さい幅と高さ */
export const FLOAT_MIN = 0.2;
/** リサイズモードで、1 回のキーで動かす大きさ */
export const FLOAT_KEY_STEP = 0.02;
/** 初めて浮かせるときの場所 */
export const FLOAT_RECT: Rect = { x: 0.51, y: 0.44, w: 0.46, h: 0.52 };

const clamp = (v: number, lo: number, hi: number) =>
  Math.min(Math.max(v, lo), hi);

/** 並びの中に収めた場所。はみ出す分は、大きさを変えずに内側へ戻す */
export function fitFloat(r: Rect): Rect {
  const w = clamp(r.w, FLOAT_MIN, 1);
  const h = clamp(r.h, FLOAT_MIN, 1);
  return { x: clamp(r.x, 0, 1 - w), y: clamp(r.y, 0, 1 - h), w, h };
}

/** 左上の角を動かさずに、大きさを w・h だけ変えた場所。並びの右と下の端で止まる */
export const sizeFloat = (r: Rect, w: number, h: number): Rect => ({
  ...r,
  w: clamp(r.w + w, FLOAT_MIN, Math.max(FLOAT_MIN, 1 - r.x)),
  h: clamp(r.h + h, FLOAT_MIN, Math.max(FLOAT_MIN, 1 - r.y)),
});

/** リサイズモードのキー：右・下で大きく、左・上で小さくする */
export function nudgeFloat(r: Rect, dir: Direction, steps: number): Rect {
  const by = steps * FLOAT_KEY_STEP;
  switch (dir) {
    case "left":
      return sizeFloat(r, -by, 0);
    case "right":
      return sizeFloat(r, by, 0);
    case "up":
      return sizeFloat(r, 0, -by);
    case "down":
      return sizeFloat(r, 0, by);
  }
}

/** 浮かせた Pane（場所 from）から dir の向きにある、並びの Pane のうち、真ん中がいちばん近いもの。無ければ undefined */
export function fromFloat(
  rects: ReadonlyMap<string, Rect>,
  from: Rect,
  dir: Direction,
): string | undefined {
  let best: { id: string; far: number } | undefined;
  for (const [id, r] of rects) {
    const x = r.x + r.w / 2 - (from.x + from.w / 2);
    const y = r.y + r.h / 2 - (from.y + from.h / 2);
    const ahead = { left: -x, right: x, up: -y, down: y }[dir];
    const far = Math.hypot(x, y);
    if (ahead > 0 && (!best || far < best.far)) best = { id, far };
  }
  return best?.id;
}

/**
 * 木 whole から Pane out を外した木（keepPanes）の Pane border key が、whole ではどの key か。key は B 側の左上の Pane なので、
 * それが out だと変わる。無ければ undefined
 */
export function wholeBorder(
  whole: PaneLayout | undefined,
  out: string,
  key: string,
): string | undefined {
  if (!whole || "pane" in whole) return undefined;
  const left = (n: PaneLayout) => layoutPanes(n).filter((id) => id !== out);
  if (left(whole.a).length > 0 && left(whole.b)[0] === key)
    return firstPane(whole.b);
  return wholeBorder(whole.a, out, key) ?? wholeBorder(whole.b, out, key);
}

/**
 * Pane の中身に渡す、浮かせた Pane の操作。浮いていなければ undefined。
 * Tab を切り替えて残している間のように、浮いて見えていても押せない間（usable が偽）は、操作を渡したまま、何もしないものにする
 * （無くすと帯が消え、中身の大きさが変わるため）。
 */
export const floatOps = (
  p: { floating: boolean; usable: () => boolean } & PaneFloat,
): PaneFloat | undefined =>
  p.floating
    ? {
        grab: (e) => {
          if (p.usable()) p.grab(e);
        },
        hide: () => {
          if (p.usable()) p.hide();
        },
      }
    : undefined;

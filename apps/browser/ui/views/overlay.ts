// 内蔵ブラウザのタブ（#202）を、画面のどこに重ねるか。DOM も Tauri も使わない（node --test で確かめられる）。
//
// タブのページは子の webview で、kisui-terminal の画面（メインの webview の DOM）より上に重なる。
// そのまま重ねると、右下の Notice・リーダーの案内・右クリックのメニュー・ダイアログが隠れてしまう。そこで:
// - ダイアログ（真ん中に出して後ろを触らせないもの）が出ている間は、ページを隠す（答えるまで、ほかの操作は止まるため）。
// - ほかの重なるものは、自分に印（OVERLAY_SELECTORS の属性）を付けて、避け方を決める。pageViews.ts は印だけを見る
//   （物の種類ごとのクラス名では選ばない。避け方の振り分けを 1 か所にそろえるため。#439）。
//   - 浮かべるもの（data-overlay。右下の Notice・リーダーの案内とキャラクター・右クリックのメニュー・ページ内検索の欄・
//     トースト）：macOS ではページを縮めず、画面をページより前に出して、ページの上に重ねる（pageViews.ts の floatsOver。
//     ページはすりガラス越しに見え、重なっている間は操作できない。Notice は閉じるまで残るので、閉じるまでページを操作できない。#439）。
//     ほかの OS は、ページの下の端をそれの上の端まで上げて避ける（縦だけ縮める。横に縮めると、ページの組み直しで文の折り返しが
//     変わり、読んでいた所を見失うため）。縮めると低くなりすぎる（MIN_HEIGHT より低い）ときは隠す。
//     Pane がもともと低いだけなら、隠さずに、その高さで出す（MIN_ROOM より低ければ隠して、理由を URL バーに出す）。
//   - これからページの上に動いてくるもの（data-overlay-hold。Workspace switcher が開いてから閉じ終わるまで）：macOS では、重なる
//     前から画面を前に出しておく（重なってから出すと、出し終わるまでの間、動いているものの上にページが見える）。ほかの OS は見ない。
//   - 上の端のもの（data-overlay-top。ページの問いの帯）：ページの上の端を下げる。
//   - 右の端のもの（data-overlay-right。隠した Floating Pane のつまみ）：ページの右の端を、その手前まで寄せる。出ている間ずっと
//     ページを使えるように、重ねずに避ける。
// - Floating Pane（data-overlay-pane。浮かべるものの 1 つ）は、自分の中のページだけは避けない。中身がページなら、下に重なるページは隠す
//   （子の webview どうしの重なりの順は、画面から決められない。aroundFloat）。
// - 重なるもの・ダイアログが無くなっても、無くなった画面が描かれるまで（PAINT_FRAMES）は、ページを前に戻さない・見せない。
//   すぐに native 側に頼むと、画面が描き直されるより先に済むことがあり、まだ見えているものの上にページが出る。

import { paneRadius } from "#desktop/panes/gap.ts";
import { IS_MAC } from "#desktop/features/commands/guiKeys.ts";
import type { Bounds, Placement } from "../features/os.ts";

export type { Bounds, Placement };

/** 重なるものが自分に付ける印（属性）。pageViews.ts は、この印でだけ重なるものを探す。 */
export const OVERLAY_SELECTORS = {
  /** ページの上に浮かべる（macOS は縮めずに重ねる。ほかの OS は、ページの下の端を上げて避ける） */
  float: "[data-overlay]",
  /** ページの上の端を下げる */
  top: "[data-overlay-top]",
  /** ページの右の端を寄せる */
  right: "[data-overlay-right]",
  /** Floating Pane の場所の印（float の印も付く） */
  pane: "[data-overlay-pane]",
  /** まだ重なっていなくても、画面をページより前に出しておく（macOS だけ） */
  hold: "[data-overlay-hold]",
} as const;

/** Floating Pane の枠。中のページを見分けるのに使う */
export const FLOAT_FRAME = "[data-float]";

/** 重なるものとページの間に空ける幅。 */
export const OVERLAY_GAP = 8;
/**
 * ページと、ページを出す場所の左右と下の端の間に空ける幅。上は URL バーが間に入る。
 * macOS は、ページ（子の webview）の角を Pane の角に沿って丸められる（pageRadius）ので、縁の線の分だけ空ける。ほかの OS は
 * 角が四角いままなので、Pane の丸い角（いちばん大きくて 18px）からはみ出さないように、内側に置く。
 * CSS の --pane-page-inset には、起動のときに同じ値を入れる（index.tsx。CSS に書いてあるのは macOS の値）。
 */
export const pageInset = (mac: boolean): number => (mac ? 1 : 6);
/** この OS での pageInset。 */
export const PAGE_INSET = pageInset(IS_MAC);

/** ページの角の丸み（CSS ピクセル）。Pane の角と、角の中心をそろえる。丸められない OS では 0。 */
export const pageRadius = (mac = IS_MAC): number =>
  mac ? Math.max(0, paneRadius() - pageInset(mac)) : 0;

/** 四角 pane（Pane か、Pane の URL バーの下）の中で、ページを出せる場所。 */
export const insidePane = (pane: Bounds): Bounds => ({
  x: pane.x + PAGE_INSET,
  y: pane.y,
  w: Math.max(0, pane.w - PAGE_INSET * 2),
  h: Math.max(0, pane.h - PAGE_INSET),
});

/** 重なるものを避けて縮めると、これより低くなるなら、ページを隠す（Pane がもともと低いだけなら隠さない）。 */
export const MIN_HEIGHT = 120;

/**
 * URL バーの下に残る高さがこれより低ければ、ページを出さない（文字 1 行ほど。出しても帯にしか見えず、出せない理由も読めない）。
 */
export const MIN_ROOM = 24;

/** 画面から物を消したあと、消えた画面が描かれるまで待つフレームの数。 */
export const PAINT_FRAMES = 2;

/**
 * 上に出ていたものが消えてから PAINT_FRAMES フレームの間、まだ出ているものとして扱うための数え役。フレームごとに 1 回、
 * 今出ているか（on）を渡す。まだ出ているとして扱うなら true。
 */
export function createLinger(): (on: boolean) => boolean {
  let left = 0;
  return (on) => {
    if (on) {
      left = PAINT_FRAMES;
      return true;
    }
    if (left === 0) return false;
    left -= 1;
    return true;
  };
}

const overlaps = (a: Bounds, b: Bounds) =>
  a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;

/** Pane の中に、ページを出せる高さが残らないか（上の端のものの下が MIN_ROOM より低い）。 */
export const noRoom = (area: Bounds, top = 0): boolean =>
  area.w <= 0 || area.h - Math.max(0, top) < MIN_ROOM;

/**
 * ページを置く四角。隠すなら null。area はページを出す場所（グリッドの場所）、overlays は上に出ているもの、
 * modal はダイアログが出ているか。top はページの上の端を下げる高さ（上の端のページの問いの帯）。
 */
export function pageBounds(
  area: Bounds,
  overlays: readonly Bounds[],
  modal: boolean,
  top = 0,
): Bounds | null {
  if (modal || noRoom(area, top)) return null;
  let bottom = area.y + area.h;
  for (const o of overlays) {
    if (o.w <= 0 || o.h <= 0 || !overlaps(area, o)) continue;
    bottom = Math.min(bottom, o.y - OVERLAY_GAP);
  }
  const y = area.y + Math.max(0, top);
  const h = bottom - y;
  if (h < Math.min(MIN_HEIGHT, area.y + area.h - y)) return null;
  return { x: area.x, y, w: area.w, h };
}

/** 右の端のもの rights と重なる分だけ、右の端を寄せた場所。 */
export function besideRight(area: Bounds, rights: readonly Bounds[]): Bounds {
  let { w } = area;
  for (const o of rights)
    if (o.w > 0 && overlaps(area, o))
      w = Math.min(w, Math.max(0, o.x - PAGE_INSET - area.x));
  return { ...area, w };
}

/**
 * Floating Pane（場所 pane。無ければ undefined）があるときの、ページの避け方。area はページを出す場所、inside はそのページが
 * Floating Pane の中にあるか、holdsPage は Floating Pane の中身がページか。
 */
export function aroundFloat(
  area: Bounds,
  float: { pane: Bounds | undefined; holdsPage: boolean },
  inside: boolean,
  native: boolean,
): { floats: readonly Bounds[]; under: boolean } {
  if (inside || !float.pane) return { floats: [], under: false };
  return {
    floats: [float.pane],
    under: native && float.holdsPage && overlaps(area, float.pane),
  };
}

/**
 * 画面をページより前に出している間の、地の形（CSS の clip-path）。ground（地の要素の四角）から、ページの四角 pages の所だけを
 * くり抜く（くり抜いた所から、後ろのページが見える）。r は、ページの下の 2 つの角の丸み。top は、上の 2 つの角の丸み
 * （URL バーの無い Detached Window のページだけ）。
 */
export function groundPath(
  ground: Bounds,
  pages: readonly Bounds[],
  r = 0,
  top = 0,
): string {
  const rect = (x: number, y: number, w: number, h: number) =>
    `M${x} ${y}h${w}v${h}h${-w}z`;
  const arc = (c: number, dx: number, dy: number) =>
    c > 0 ? `a${c} ${c} 0 0 1 ${dx} ${dy}` : "";
  const hole = (p: Bounds) => {
    const x = p.x - ground.x;
    const y = p.y - ground.y;
    const max = Math.min(p.w, p.h) / 2;
    const [t, b] = [Math.min(top, max), Math.min(r, max)];
    if (t <= 0 && b <= 0) return rect(x, y, p.w, p.h);
    return [
      `M${x + t} ${y}h${p.w - 2 * t}`,
      arc(t, t, t),
      `v${p.h - t - b}`,
      arc(b, -b, b),
      `h${2 * b - p.w}`,
      arc(b, -b, -b),
      `v${t + b - p.h}`,
      arc(t, t, -t),
      "z",
    ].join("");
  };
  const holes = pages.map(hole);
  return `path(evenodd, "${[rect(0, 0, ground.w, ground.h), ...holes].join("")}")`;
}

/** CSS ピクセルの四角を、Window の論理ピクセルにする（画面全体の大きさ zoom を掛ける）。端は整数に丸める。 */
export function toLogical(b: Bounds, zoom: number): Bounds {
  const x = Math.round(b.x * zoom);
  const y = Math.round(b.y * zoom);
  return {
    x,
    y,
    w: Math.round((b.x + b.w) * zoom) - x,
    h: Math.round((b.y + b.h) * zoom) - y,
  };
}

/**
 * native 側に渡す、ページを置く場所。四角 `b`（CSS ピクセル）と、それを測ったときの viewport の大きさ（CSS ピクセル）を、
 * Window の論理ピクセルにする。r は、ページの角の丸み（CSS ピクセル）。viewport の大きさも渡すのは、native 側が、viewport が Window のどこにあるかを決めるため（#442）。
 */
export function placeIn(
  b: Bounds,
  viewport: { w: number; h: number },
  zoom: number,
  r = 0,
): Placement {
  return {
    ...toLogical(b, zoom),
    vw: Math.round(viewport.w * zoom),
    vh: Math.round(viewport.h * zoom),
    r: r * zoom,
  };
}

/**
 * ページの上に浮かべる（縮めずに、ページの上に重ねる）ものが、ページを出す場所に重なっているか。
 * 重なっていれば、画面（メインの webview）をページより前に出し、ページはすりガラス越しに見せる（pageViews.ts）。
 */
export function floatsOver(area: Bounds, floats: readonly Bounds[]): boolean {
  return floats.some((o) => o.w > 0 && o.h > 0 && overlaps(area, o));
}

/**
 * ページにキーを向けてよいか。浮かべるものがページに重なっている間と、リーダーに入っている間は向けない。
 * リーダーの途中でページにキーを向けると、画面（メインの webview）がキーを失い、リーダーが閉じる（#256）。
 */
export function mayFocusPage(floating: boolean, leaderOpen: boolean): boolean {
  return !floating && !leaderOpen;
}

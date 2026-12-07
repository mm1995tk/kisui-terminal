// Detached Window（タブを 1 つ表示する別の Window。設計は docs/design/ の Detached Window の文書）に置いた、内蔵ブラウザのタブのページ（#608）。
// その Window の画面が、外（Tauri の殻。src-tauri/src/browser.rs）に頼むことと、ページを置く場所の決め方。
// DOM も Tauri も使わない。本物は infrastructure/tauri/detachedPage.ts にあり、index.tsx が渡す。
//
// 殻は、頼んだ画面の Window が今持っているタブのページだけを動かす（画面はタブの id を渡さない。ほかの Window のタブを
// 動かせない）。タブを移す・戻すのは Main Window の画面だけで、ここには無い。

import type { KeyLike } from "../commands/guiKeys.ts";
import type { Bounds, Placement } from "./os.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** Detached Window の画面が、自分の Window にあるページについて、外（Tauri の殻）に頼むこと。 */
export interface DetachedPageOs {
  /**
   * ページを b に置いて見せる。この Window にページが無ければ（タブを持っていない・まだ移っていない）失敗する。
   * Window の形が変わったときは、殻（macOS）が、次にこれを呼ぶまで、自分でページを追従させる。
   */
  placePage(b: Placement): Promise<void>;
  /** ページにキーを向ける。 */
  focusPage(): Promise<void>;
  /** この Window にページが置かれた（殻が、ページを移し終えた）。画面は、場所を測って置く。 */
  onPageHeld(h: () => void): Promise<Off>;
  /**
   * ページにキーがあるときに、リーダーか Shortcut が押された（殻がキーをこの Window の画面に移してから届く）。
   * Main Window の画面には届かない（殻は、そのタブを今持っている Window の画面にだけ送る）。
   */
  onPageKey(h: (e: KeyLike) => void): Promise<Off>;
}

/**
 * ページを置く場所。画面の中の四角 area（CSS ピクセル）いっぱいに置く。viewport は、四角を測ったときの画面の大きさ。
 * Detached Window の画面は、表示の大きさ（webview の zoom）を変えないので、CSS ピクセルがそのまま論理ピクセルになる。
 */
export function pagePlacement(
  area: Bounds,
  viewport: { w: number; h: number },
): Placement {
  return {
    x: Math.round(area.x),
    y: Math.round(area.y),
    w: Math.round(area.w),
    h: Math.round(area.h),
    vw: Math.round(viewport.w),
    vh: Math.round(viewport.h),
  };
}

/** 同じ場所か（変わったときだけ殻に送る）。 */
export function samePlacement(a: Placement | null, b: Placement): boolean {
  return (
    a !== null &&
    a.x === b.x &&
    a.y === b.y &&
    a.w === b.w &&
    a.h === b.h &&
    a.vw === b.vw &&
    a.vh === b.vh
  );
}

// 内蔵ブラウザのタブのページを置く場所（native 側に渡す Placement）の比べ方。DOM も Tauri も使わない。
// ページを置く画面（Main Window の画面と、Detached Window の画面）が、どちらもこれで比べる。

import type { Placement } from "./os.ts";

/** 同じ場所か（変わったときだけ native 側に送る）。viewport の大きさが変わったときも、native 側が決め直せるように送る。 */
export function samePlace(a: Placement | null, b: Placement | null): boolean {
  if (a === null || b === null) return a === b;
  return (
    a.x === b.x &&
    a.y === b.y &&
    a.w === b.w &&
    a.h === b.h &&
    a.vw === b.vw &&
    a.r === b.r &&
    a.vh === b.vh
  );
}

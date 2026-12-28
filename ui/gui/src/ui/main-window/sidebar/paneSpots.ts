// サイドバーの見出し（SideHead.tsx）の、Pane の並びの小さな図の計算。画面と同じ割合で、Pane 1 つを四角 1 つにする。
import type { Rect } from "../../../panes/tree.ts";

/** 図の大きさ（px）。 */
export const SPOTS = { width: 24, height: 16 } as const;

/** 四角と四角の間（px）。 */
const GAP = 2;
/** 四角の線の太さ（px）。 */
const LINE = 1;

/** 図の四角 1 つ。線の真ん中を通る形（px）。 */
export interface Spot extends Rect {
  id: string;
}

/** 辺 1 つ分：割合 at から size を、長さ total（px）の中の、始まりと長さにする。隣があれば、間の半分ずつを空ける。 */
function span(at: number, size: number, total: number): [number, number] {
  const near = (v: number, edge: number) => Math.abs(v - edge) < 1e-9;
  const from = at * total + (near(at, 0) ? 0 : GAP / 2);
  const to = (at + size) * total - (near(at + size, 1) ? 0 : GAP / 2);
  // とても細い Pane でも、線は見せる
  return [from + LINE / 2, Math.max(0.5, to - from - LINE)];
}

/** Pane の場所 rects（id → 並びの中の割合）を、図の四角にする。 */
export function paneSpots(rects: ReadonlyMap<string, Rect>): Spot[] {
  return [...rects].map(([id, r]) => {
    const [x, w] = span(r.x, r.w, SPOTS.width);
    const [y, h] = span(r.y, r.h, SPOTS.height);
    return { id, x, y, w, h };
  });
}

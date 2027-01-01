// Pane と Pane border を、並びの中のどこに置くかの計算。分割の木（tree.ts）の割合と、すき間の幅（px）から、CSS の値にする。
import type { Bar, Rect } from "./tree.ts";

/**
 * Pane border のつまみの、いちばん狭い幅（px）。すき間がこれより狭いときは、両側の Pane の縁に少し重ねる
 * （Pane の内側の余白の上だけで、中身にはかからない）。
 */
const MIN_GRIP = 6;

/** 隠している Pane の数を出す行（PaneGrid.tsx の .pane-others）の高さ（px）。 */
export const OTHERS_HEIGHT = 18;

const pct = (v: number) => `${v * 100}%`;

/** 見せずに描いたまま残している Tab（behind）のうち、Pane p のあるもの。出している Tab（tab）にもあれば、そちらのものとして undefined。 */
export const behindOf = <P, T extends { panes: readonly P[] }>(
  tab: { panes: readonly P[] },
  behind: readonly T[],
  p: P,
): T | undefined =>
  tab.panes.includes(p) ? undefined : behind.find((t) => t.panes.includes(p));

/**
 * 描く Pane の並び next を、前の並び was の順に合わせる：残るものは前の順のまま、増えたものは後ろに足す。
 * 要素を並べ替えると、WebView が一度外して入れ直し、中のスクロールの位置とフォーカスが消えるため（場所は絶対位置で決まるので、
 * 要素の順は見た目に関わらない）。重なったものは 1 つにする。
 */
export function keepOrder<P>(was: readonly P[], next: readonly P[]): P[] {
  const live = new Set(next);
  return [...new Set([...was.filter((p) => live.has(p)), ...next])];
}

/**
 * Pane id の場所（親の中の割合 rects と、すき間 gap から）。zoomed の間は、どの Pane も全体に広げる。ただし、隠している Pane の
 * 数を出す行の分は、上に空ける（中身の上に重ねると、App が右上に出すものと字が重なる）。
 */
export function panePlace(
  rects: ReadonlyMap<string, Rect>,
  id: string,
  zoomed: boolean,
  gap: number,
): Record<string, string> {
  if (rects.size <= 1) return { inset: "0" };
  if (zoomed) return { inset: `${OTHERS_HEIGHT}px 0 0` };
  const r = rects.get(id);
  if (!r) return { display: "none" };
  // Pane どうしの間はすき間（Pane border のつまみの場所）。外側の縁のすき間は、この並びを置く側が空ける
  const half = (v: number, edge: number) =>
    Math.abs(v - edge) < 1e-9 ? 0 : gap / 2;
  const left = half(r.x, 0);
  const top = half(r.y, 0);
  const right = half(r.x + r.w, 1);
  const bottom = half(r.y + r.h, 1);
  return {
    left: `calc(${pct(r.x)} + ${left}px)`,
    top: `calc(${pct(r.y)} + ${top}px)`,
    width: `calc(${pct(r.w)} - ${left + right}px)`,
    height: `calc(${pct(r.h)} - ${top + bottom}px)`,
  };
}

/**
 * 浮かせた Pane の場所。並びの Pane・Pane border のつまみ（z-index 5）より上に重ね、影を濃くする
 * （影の変数を、pane.css が読む）。
 */
export const floatPlace = (r: Rect): Record<string, string> => ({
  left: pct(r.x),
  top: pct(r.y),
  width: pct(r.w),
  height: pct(r.h),
  "z-index": "10",
  "--shadow-pane": "var(--shadow-pane-float)",
  "--shadow-pane-focus": "var(--shadow-pane-float-focus)",
});

/** Pane border のつまみの場所。すき間 gap の真ん中に重ねる。 */
export function barPlace(
  { node: n, ratio, dir }: Bar,
  gap: number,
): Record<string, string> {
  const grip = Math.max(gap, MIN_GRIP);
  return dir === "right"
    ? {
        left: `calc(${pct(n.x + n.w * ratio)} - ${grip / 2}px)`,
        top: pct(n.y),
        width: `${grip}px`,
        height: pct(n.h),
      }
    : {
        left: pct(n.x),
        top: `calc(${pct(n.y + n.h * ratio)} - ${grip / 2}px)`,
        width: pct(n.w),
        height: `${grip}px`,
      };
}

/** 並びの大きさ（px）が size のとき、つかんだ所から moved（px）動かした Pane border の割合。 */
export function draggedRatio(
  bar: Bar,
  size: { width: number; height: number },
  moved: { x: number; y: number },
): number {
  // 節の幅か高さ（px）。並びの内側に対する割合で置いている
  const [span, by] =
    bar.dir === "right"
      ? [size.width * bar.node.w, moved.x]
      : [size.height * bar.node.h, moved.y];
  return bar.ratio + by / (span || 1);
}

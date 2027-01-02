// Pane と Pane border を、並びの中のどこに置くかの計算。分割の木（tree.ts）の割合と、すき間の幅（px）から、CSS の値にする。
import type { Bar } from "./border.ts";
import type { Rect } from "./tree.ts";

/**
 * Pane border のつまみの、いちばん狭い幅（px）。すき間がこれより狭いときは、両側の Pane の縁に少し重ねる
 * （Pane の内側の余白の上だけで、中身にはかからない）。
 */
const MIN_GRIP = 6;

/** 隠している Pane の数を出す行（pane_grid.tsx の .pane-others）の高さ（px）。 */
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  type PaneLayout = import("./tree.ts").PaneLayout;
  const { layoutBars } = await import("./border.ts");
  const { layoutRects } = await import("./tree.ts");

  // Pane と Pane border の場所の計算（place.ts）を確かめる。

  /** 左に a、右の上に b、右の下に c。 */
  const tree: PaneLayout = {
    dir: "right",
    ratio: 0.25,
    a: { pane: "a" },
    b: { dir: "down", ratio: 0.5, a: { pane: "b" }, b: { pane: "c" } },
  };
  const rects = layoutRects(tree);

  describe("panePlace", () => {
    it("隣と接する縁だけ、すき間の半分を引く", () => {
      expect(panePlace(rects, "a", false, 8)).toStrictEqual({
        left: "calc(0% + 0px)",
        top: "calc(0% + 0px)",
        width: "calc(25% - 4px)",
        height: "calc(100% - 0px)",
      });
      expect(panePlace(rects, "c", false, 8)).toStrictEqual({
        left: "calc(25% + 4px)",
        top: "calc(50% + 4px)",
        width: "calc(75% - 4px)",
        height: "calc(50% - 4px)",
      });
    });

    it("両側に隣があれば、両側から引く", () => {
      const row = layoutRects({
        dir: "right",
        ratio: 0.25,
        a: { pane: "a" },
        b: { dir: "right", ratio: 0.5, a: { pane: "b" }, b: { pane: "c" } },
      });
      expect(panePlace(row, "b", false, 8).width).toBe("calc(37.5% - 8px)");
    });

    it("1 つだけのときは全体に広げ、木に無い Pane は出さない", () => {
      const one = layoutRects({ pane: "a" });
      expect(panePlace(one, "a", false, 8)).toStrictEqual({ inset: "0" });
      expect(panePlace(one, "a", true, 8)).toStrictEqual({ inset: "0" });
      expect(panePlace(rects, "x", false, 8)).toStrictEqual({
        display: "none",
      });
    });

    it("1 つだけを出しているときは、隠している数を出す行を上に空けて広げる", () => {
      expect(panePlace(rects, "b", true, 8)).toStrictEqual({
        inset: `${OTHERS_HEIGHT}px 0 0`,
      });
    });
  });

  describe("behindOf", () => {
    const [a, b, c] = [{ id: "a" }, { id: "b" }, { id: "c" }];

    it("残している Tab が無ければ、どの Pane も出している Tab のもの（Tab を読むたびに作り直して渡しても）", () => {
      expect(behindOf({ panes: [a] }, [], a)).toBeUndefined();
      expect(behindOf({ panes: [] }, [], a)).toBeUndefined();
    });

    it("残している Tab だけにある Pane は、その Tab のもの。出している Tab にもあれば、出している Tab のもの", () => {
      const behind = [{ panes: [b] }, { panes: [a, c] }];
      expect(behindOf({ panes: [a] }, behind, b)).toBe(behind[0]);
      expect(behindOf({ panes: [a] }, behind, c)).toBe(behind[1]);
      expect(behindOf({ panes: [a] }, behind, a)).toBeUndefined();
    });
  });

  describe("keepOrder", () => {
    it("残るものは前の順のまま、増えたものは後ろに足し、重なったものは 1 つにする", () => {
      expect(keepOrder(["a", "b", "c"], ["c", "d", "a", "d"])).toStrictEqual([
        "a",
        "c",
        "d",
      ]);
      expect(keepOrder([], ["b", "a"])).toStrictEqual(["b", "a"]);
    });
  });

  describe("barPlace", () => {
    const [right, down] = layoutBars(tree);

    it("つまみは、すき間の真ん中に重なる", () => {
      expect(barPlace(right, 8)).toStrictEqual({
        left: "calc(25% - 4px)",
        top: "0%",
        width: "8px",
        height: "100%",
      });
      expect(barPlace(down, 8)).toStrictEqual({
        left: "25%",
        top: "calc(50% - 4px)",
        width: "75%",
        height: "8px",
      });
    });

    it("すき間が 0 でも、つかめる幅を残す", () => {
      expect(barPlace(right, 0).width).toBe("6px");
      expect(barPlace(right, 0).left).toBe("calc(25% - 3px)");
    });
  });

  describe("draggedRatio", () => {
    const [right, down] = layoutBars(tree);
    const size = { width: 1000, height: 400 };

    it("動かした px を、その節の幅か高さに対する割合にして足す", () => {
      expect(draggedRatio(right, size, { x: 100, y: 50 })).toBe(0.35);
      expect(draggedRatio(down, size, { x: 100, y: -100 })).toBe(0.25);
    });

    it("まだ大きさが無くても、数になる", () => {
      const none = { width: 0, height: 0 };
      expect(draggedRatio(right, none, { x: 0, y: 0 })).toBe(0.25);
    });
  });
}
